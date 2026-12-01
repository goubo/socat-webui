package server

import (
	"bytes"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"socat-webui/web"
)

func mountSPA(r *gin.Engine, basePath string) {
	dist, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(dist))
	index, indexErr := fs.ReadFile(dist, "index.html")
	if basePath != "" {
		fileServer = http.StripPrefix(basePath, fileServer)
		index = bytes.Replace(index, []byte(`<base href="/">`), []byte(`<base href="`+basePath+`/">`), 1)
	}

	r.NoRoute(func(c *gin.Context) {
		requestPath := c.Request.URL.Path
		if basePath != "" && requestPath == basePath {
			location := *c.Request.URL
			location.Path += "/"
			location.RawPath = ""
			c.Redirect(http.StatusPermanentRedirect, location.RequestURI())
			return
		}
		if !strings.HasPrefix(requestPath, basePath+"/") {
			c.Status(http.StatusNotFound)
			return
		}
		relativePath := strings.TrimPrefix(requestPath, basePath)
		if strings.HasPrefix(relativePath, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"code": "not_found", "message": "接口不存在"})
			return
		}
		name := strings.TrimPrefix(relativePath, "/")
		if name != "" {
			if f, err := dist.Open(name); err == nil {
				f.Close()
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		if indexErr != nil || len(index) == 0 {
			c.String(http.StatusNotFound, "前端资源未构建")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
}

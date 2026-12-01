package config

import (
	"flag"
	"fmt"
	"net"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
)

const (
	DefaultListen = "0.0.0.0"
	DefaultPort   = 15200
	DefaultDBPath = "socat-webui.db"
)

type Config struct {
	Listen    string
	Port      int
	DBPath    string
	SocatPath string // 显式 socat 路径；空则使用 PATH
	BasePath  string // 空表示根路径，否则以 / 开头且无尾斜杠
}

var basePathPattern = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)+$`)

// NormalizeBasePath 校验可直接用于 URL、HTML 和 systemd 参数的路径前缀。
func NormalizeBasePath(value string) (string, error) {
	prefix := strings.TrimSuffix(value, "/")
	if prefix != "" && (!basePathPattern.MatchString(prefix) || path.Clean(prefix) != prefix) {
		return "", fmt.Errorf("WebUI 路径前缀 %q 无效，应为 / 或类似 /socat 的绝对路径", value)
	}
	return prefix, nil
}

func (c Config) ListenAddr() string {
	return net.JoinHostPort(c.Listen, strconv.Itoa(c.Port))
}

// Parse 解析 serve 参数，优先级为命令行参数、环境变量、默认值。
func Parse(args []string) (Config, error) {
	cfg := Config{
		Listen:    envOr("SOCAT_WEBUI_LISTEN", DefaultListen),
		Port:      DefaultPort,
		DBPath:    envOr("SOCAT_WEBUI_DB", DefaultDBPath),
		SocatPath: os.Getenv("SOCAT_WEBUI_SOCAT"),
		BasePath:  os.Getenv("SOCAT_WEBUI_BASE_PATH"),
	}
	if v := os.Getenv("SOCAT_WEBUI_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("环境变量 SOCAT_WEBUI_PORT 无效: %w", err)
		}
		cfg.Port = p
	}

	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.StringVar(&cfg.Listen, "listen", cfg.Listen, "WebUI 监听地址")
	fs.IntVar(&cfg.Port, "port", cfg.Port, "WebUI 监听端口")
	fs.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite 数据文件路径")
	fs.StringVar(&cfg.SocatPath, "socat-path", cfg.SocatPath, "socat 可执行文件路径（默认查 PATH）")
	fs.StringVar(&cfg.BasePath, "base-path", cfg.BasePath, "WebUI 路径前缀（默认 /）")
	if err := fs.Parse(args); err != nil {
		return Config{}, fmt.Errorf("解析启动参数: %w", err)
	}

	if cfg.Port < 1 || cfg.Port > 65535 {
		return Config{}, fmt.Errorf("监听端口超出范围 [1,65535]: %d", cfg.Port)
	}
	basePath, err := NormalizeBasePath(cfg.BasePath)
	if err != nil {
		return Config{}, err
	}
	cfg.BasePath = basePath
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

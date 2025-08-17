package log

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func NewSlog() *slog.Logger {
	opts := &slog.HandlerOptions{
		AddSource: true, // 开启 source 输出
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// 缩短 source 的路径
			if a.Key == slog.SourceKey {
				src, ok := a.Value.Any().(*slog.Source)
				if ok {
					a.Value = slog.StringValue(fmt.Sprintf("%s:%d", shortSource(src.File), src.Line))
				}
			}
			// 格式化时间字段
			if a.Key == slog.TimeKey {
				if t, ok := a.Value.Any().(time.Time); ok {
					a.Value = slog.StringValue(t.Format("2006-01-02T15:04:05"))
				}
			}
			return a
		},
	}

	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}

// 缩短 source，只保留最后两级目录 + 文件名
func shortSource(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	n := len(parts)
	if n <= 2 {
		return path
	}
	return strings.Join(parts[n-2:], "/")
}

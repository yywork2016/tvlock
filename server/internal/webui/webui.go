package webui

import (
	"embed"
	"io/fs"
)

// static 下是无构建的运营后台页面，随二进制一起发布。
//
//go:embed all:static
var static embed.FS

// FS 返回以 static 为根的只读文件系统，供 Gin 挂载到 /admin。
func FS() fs.FS {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

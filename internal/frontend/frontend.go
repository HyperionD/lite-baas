package frontend

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist/*
var distFS embed.FS

// DistFS 返回嵌入的前端文件系统，用于读取文件。
func DistFS() fs.FS {
	return distFS
}

// AssetsFS 返回 assets 子目录的文件系统。
func AssetsFS() fs.FS {
	sub, err := fs.Sub(distFS, "dist/assets")
	if err != nil {
		return distFS // fallback
	}
	return sub
}

// Handler 返回前端静态文件的 http.Handler。
func Handler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return nil
	}
	return http.FileServer(http.FS(sub))
}

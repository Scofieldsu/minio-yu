package yuconsoleassets

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var assets embed.FS

// GetAssets 返回嵌入的前端静态资源
func GetAssets() fs.FS {
	sub, err := fs.Sub(assets, "dist")
	if err != nil {
		panic("yuconsoleassets: failed to create sub filesystem: " + err.Error())
	}
	return sub
}

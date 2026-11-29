package yuconsoleassets

import (
	"embed"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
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

// ShareCodeRe 是分享码的格式。
var ShareCodeRe = regexp.MustCompile(`^[A-Za-z0-9]{1,32}$`)

// Handler 返回嵌入资源的 SPA 处理器。
func Handler() http.Handler { return NewHandler(GetAssets()) }

// NewHandler 提供前端页面：静态文件直接返回；分享链接 /s/<code> 跳到 hash 路由；
// 其余路径（前端路由）返回 index.html。
func NewHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(fsys))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/s/"):
			code := strings.TrimPrefix(r.URL.Path, "/s/")
			if !ShareCodeRe.MatchString(code) {
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, "/#/s/"+code, http.StatusFound)
		case strings.HasPrefix(r.URL.Path, "/assets/"):
			// Vite 产物文件名带内容 hash，可长期缓存
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			fileServer.ServeHTTP(w, r)
		case strings.Contains(r.URL.Path, "."):
			fileServer.ServeHTTP(w, r)
		default:
			w.Header().Set("Cache-Control", "no-cache")
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
		}
	})
}

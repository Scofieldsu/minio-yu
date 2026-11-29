// Copyright (c) 2015-2021 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package cmd

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/minio/minio/pkg/yuconsoleassets"
)

// wrapConsoleHandler 包装 console handler，注入 Yu API 和 Yu Console SPA
func wrapConsoleHandler(consoleHandler http.Handler) http.Handler {
	yuFS := yuconsoleassets.GetAssets()
	yuSPA := yuSPAHandler(yuFS)
	yuStorageStart()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "MinIO Yu")

		switch {
		// Yu API（新增）
		case strings.HasPrefix(r.URL.Path, "/api/v1/yu/"):
			handleYuAPI(w, r)
		// 分享链接 /s/<code>：前端用 hash 路由
		case strings.HasPrefix(r.URL.Path, "/s/"):
			code := strings.TrimPrefix(r.URL.Path, "/s/")
			if !yuShareCodeRe.MatchString(code) {
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, "/#/s/"+code, http.StatusFound)
		// Console API + WS（复用）
		case strings.HasPrefix(r.URL.Path, "/api"), strings.HasPrefix(r.URL.Path, "/ws"):
			consoleHandler.ServeHTTP(w, r)
		// Yu Console SPA
		default:
			yuSPA.ServeHTTP(w, r)
		}
	})
}

// yuSPAHandler 静态文件直接返回；其余路径（前端路由）返回 index.html
func yuSPAHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(fsys))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			// Vite 产物文件名带内容 hash，可长期缓存
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			fileServer.ServeHTTP(w, r)
			return
		}
		if strings.Contains(r.URL.Path, ".") {
			fileServer.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		fileServer.ServeHTTP(w, r2)
	})
}

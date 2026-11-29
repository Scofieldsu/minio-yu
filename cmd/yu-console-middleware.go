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
	"net/http"
	"strings"

	"github.com/minio/minio/pkg/yuconsoleassets"
)

// wrapConsoleHandler 包装 console handler，注入 Yu API 和 Yu Console SPA
func wrapConsoleHandler(consoleHandler http.Handler) http.Handler {
	yuSPA := yuconsoleassets.Handler()
	yuStorageStart()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "MinIO Yu")

		switch {
		// Yu API（新增）
		case strings.HasPrefix(r.URL.Path, "/api/v1/yu/"):
			handleYuAPI(w, r)
		// Console API + WS（复用）
		case strings.HasPrefix(r.URL.Path, "/api"), strings.HasPrefix(r.URL.Path, "/ws"):
			consoleHandler.ServeHTTP(w, r)
		// Yu Console SPA 与分享链接 /s/<code>
		default:
			yuSPA.ServeHTTP(w, r)
		}
	})
}

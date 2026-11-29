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
	"encoding/json"
	"net/http"

	"github.com/minio/madmin-go/v3"
)

// GET    /api/v1/yu/access-keys?user=alice   列表
// GET    /api/v1/yu/access-keys/:key         详情
// POST   /api/v1/yu/access-keys              创建
// PUT    /api/v1/yu/access-keys/:key         更新
// DELETE /api/v1/yu/access-keys/:key         删除
func yuHandleAccessKeys(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	name := yuName(r, "/api/v1/yu/access-keys")

	switch r.Method {
	case http.MethodGet:
		if name == "" {
			user := r.URL.Query().Get("user")
			resp, err := mc.ListServiceAccounts(r.Context(), user)
			if err != nil {
				yuAdminError(w, err)
				return
			}
			yuJSON(w, http.StatusOK, resp)
			return
		}
		info, err := mc.InfoServiceAccount(r.Context(), name)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		yuJSON(w, http.StatusOK, info)

	case http.MethodPost:
		var req madmin.AddServiceAccountReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		creds, err := mc.AddServiceAccount(r.Context(), req)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		yuJSON(w, http.StatusCreated, creds)

	case http.MethodPut:
		if name == "" {
			yuError(w, http.StatusBadRequest, "access key required")
			return
		}
		var req madmin.UpdateServiceAccountReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := mc.UpdateServiceAccount(r.Context(), name, req); err != nil {
			yuAdminError(w, err)
			return
		}
		w.WriteHeader(http.StatusOK)

	case http.MethodDelete:
		if name == "" {
			yuError(w, http.StatusBadRequest, "access key required")
			return
		}
		if err := mc.DeleteServiceAccount(r.Context(), name); err != nil {
			yuAdminError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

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
	"strings"

	"github.com/minio/console/pkg/auth"
	"github.com/minio/madmin-go/v3"
)

// handleYuAPI 处理 Yu API 请求（认证 + 路由分发）
func handleYuAPI(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, yuSharePrefix) {
		yuHandleShareAPI(w, r)
		return
	}
	claims, err := auth.GetClaimsFromTokenInRequest(r)
	if err != nil {
		yuError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	mc, err := newYuAdminClient(r, claims)
	if err != nil {
		yuError(w, http.StatusInternalServerError, err.Error())
		return
	}

	path := r.URL.Path
	switch {
	case path == "/api/v1/yu/whoami":
		yuHandleWhoami(w, r, mc)
	case strings.HasPrefix(path, "/api/v1/yu/users"):
		yuHandleUsers(w, r, mc)
	case strings.HasPrefix(path, "/api/v1/yu/groups"):
		yuHandleGroups(w, r, mc)
	case path == "/api/v1/yu/policies/attach" || path == "/api/v1/yu/policies/detach":
		yuHandlePolicyAttach(w, r, mc)
	case strings.HasPrefix(path, "/api/v1/yu/policies"):
		yuHandlePolicies(w, r, mc)
	case strings.HasPrefix(path, "/api/v1/yu/access-keys"):
		yuHandleAccessKeys(w, r, mc)
	case strings.HasPrefix(path, "/api/v1/yu/buckets"):
		yuHandleBuckets(w, r, claims)
	case path == "/api/v1/yu/capacity":
		yuHandleCapacity(w, r, mc)
	case strings.HasPrefix(path, "/api/v1/yu/config"):
		yuHandleConfig(w, r, mc)
	case strings.HasPrefix(path, yuStoragePrefix):
		yuHandleStorage(w, r, claims, mc)
	default:
		http.NotFound(w, r)
	}
}

// yuAdminError 统一处理 madmin 错误并响应
func yuAdminError(w http.ResponseWriter, err error) {
	// madmin 错误通常包含 HTTP 状态码，这里简化为 500
	// 更完善的处理应解析 err 内容判断 404/403/409 等
	yuError(w, http.StatusInternalServerError, err.Error())
}

// yuError 返回 JSON 错误响应
func yuError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"error": msg,
		"code":  http.StatusText(code),
	})
}

// yuJSON 返回 JSON 成功响应
func yuJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

// yuName 从路径提取资源名，如 /api/v1/yu/users/alice → alice
func yuName(r *http.Request, prefix string) string {
	return strings.Trim(strings.TrimPrefix(r.URL.Path, prefix), "/")
}

// --- Users ---

func yuHandleUsers(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	name := yuName(r, "/api/v1/yu/users")

	switch r.Method {
	case http.MethodGet:
		if name == "" {
			users, err := mc.ListUsers(r.Context())
			if err != nil {
				yuError(w, http.StatusInternalServerError, err.Error())
				return
			}
			yuJSON(w, http.StatusOK, users)
		} else {
			user, err := mc.GetUserInfo(r.Context(), name)
			if err != nil {
				yuError(w, http.StatusNotFound, err.Error())
				return
			}
			yuJSON(w, http.StatusOK, user)
		}

	case http.MethodPost:
		var req struct {
			AccessKey string `json:"accessKey"`
			SecretKey string `json:"secretKey"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if len(req.AccessKey) < 3 || len(req.SecretKey) < 8 {
			yuError(w, http.StatusBadRequest, "accessKey min 3, secretKey min 8 chars")
			return
		}
		if err := mc.AddUser(r.Context(), req.AccessKey, req.SecretKey); err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusCreated)

	case http.MethodPut:
		if name == "" {
			yuError(w, http.StatusBadRequest, "user name required")
			return
		}
		var req struct {
			Status *string `json:"status"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Status != nil {
			status := madmin.AccountEnabled
			if *req.Status == "disabled" {
				status = madmin.AccountDisabled
			}
			if err := mc.SetUserStatus(r.Context(), name, status); err != nil {
				yuError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		w.WriteHeader(http.StatusOK)

	case http.MethodDelete:
		if name == "" {
			yuError(w, http.StatusBadRequest, "user name required")
			return
		}
		if err := mc.RemoveUser(r.Context(), name); err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

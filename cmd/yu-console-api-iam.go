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
	"sort"
	"strings"

	"github.com/minio/madmin-go/v3"
)

// yuPolicyItem 是策略列表项
type yuPolicyItem struct {
	Name   string          `json:"name"`
	Policy json.RawMessage `json:"policy"`
}

// GET    /api/v1/yu/policies               列表 [{name, policy}]
// GET    /api/v1/yu/policies/:name         详情
// GET    /api/v1/yu/policies/:name/entities 绑定的用户和组
// POST   /api/v1/yu/policies               {name, policy}
// PUT    /api/v1/yu/policies/:name         {policy}
// DELETE /api/v1/yu/policies/:name
func yuHandlePolicies(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	name := yuName(r, "/api/v1/yu/policies")
	if n, ok := strings.CutSuffix(name, "/entities"); ok && r.Method == http.MethodGet {
		yuPolicyEntities(w, r, mc, n)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if name == "" {
			policies, err := mc.ListCannedPolicies(r.Context())
			if err != nil {
				yuAdminError(w, err)
				return
			}
			items := make([]yuPolicyItem, 0, len(policies))
			for n, p := range policies {
				items = append(items, yuPolicyItem{Name: n, Policy: p})
			}
			sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
			yuJSON(w, http.StatusOK, items)
			return
		}
		policy, err := mc.InfoCannedPolicyV2(r.Context(), name)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		yuJSON(w, http.StatusOK, yuPolicyItem{Name: policy.PolicyName, Policy: policy.Policy})

	case http.MethodPost, http.MethodPut:
		var req yuPolicyItem
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if r.Method == http.MethodPut {
			req.Name = name
		}
		if req.Name == "" || len(req.Policy) == 0 {
			yuError(w, http.StatusBadRequest, "policy name and document required")
			return
		}
		// AddCannedPolicy 对同名策略是覆盖写
		if err := mc.AddCannedPolicy(r.Context(), req.Name, req.Policy); err != nil {
			yuAdminError(w, err)
			return
		}
		w.WriteHeader(http.StatusOK)

	case http.MethodDelete:
		if name == "" {
			yuError(w, http.StatusBadRequest, "policy name required")
			return
		}
		if err := mc.RemoveCannedPolicy(r.Context(), name); err != nil {
			yuAdminError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

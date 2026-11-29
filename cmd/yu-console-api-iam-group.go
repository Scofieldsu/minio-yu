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

	"github.com/minio/madmin-go/v3"
)

// yuGroupInfo 带计数的组信息
type yuGroupInfo struct {
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	Members     []string  `json:"members"`
	Policy      string    `json:"policy"`
	MemberCount int       `json:"memberCount"`
}

// GET    /api/v1/yu/groups                列表（带详情）
// GET    /api/v1/yu/groups/:name          详情
// POST   /api/v1/yu/groups                {name, members}
// PUT    /api/v1/yu/groups/:name/members  {members, isRemove}
// PUT    /api/v1/yu/groups/:name/status   {status}
// DELETE /api/v1/yu/groups/:name
func yuHandleGroups(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	name := yuName(r, "/api/v1/yu/groups")

	if n, ok := strings.CutSuffix(name, "/status"); ok && r.Method == http.MethodPut {
		yuGroupStatus(w, r, mc, n)
		return
	}
	if n, ok := strings.CutSuffix(name, "/members"); ok && r.Method == http.MethodPut {
		yuGroupMembers(w, r, mc, n)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if name == "" {
			// 列表：获取所有组名后并发 GetGroupDescription
			names, err := mc.ListGroups(r.Context())
			if err != nil {
				yuAdminError(w, err)
				return
			}
			result := make([]yuGroupInfo, 0, len(names))
			for _, n := range names {
				desc, err := mc.GetGroupDescription(r.Context(), n)
				if err != nil {
					continue
				}
				result = append(result, yuGroupInfo{
					Name: desc.Name, Status: desc.Status, Members: desc.Members,
					Policy: desc.Policy, MemberCount: len(desc.Members),
				})
			}
			yuJSON(w, http.StatusOK, result)
			return
		}
		desc, err := mc.GetGroupDescription(r.Context(), name)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		yuJSON(w, http.StatusOK, yuGroupInfo{
			Name: desc.Name, Status: desc.Status, Members: desc.Members,
			Policy: desc.Policy, MemberCount: len(desc.Members),
		})

	case http.MethodPost:
		var req struct {
			Name    string   `json:"name"`
			Members []string `json:"members,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" {
			yuError(w, http.StatusBadRequest, "group name required")
			return
		}
		if err := mc.UpdateGroupMembers(r.Context(), madmin.GroupAddRemove{
			Group:    req.Name,
			Members:  req.Members,
			IsRemove: false,
		}); err != nil {
			yuAdminError(w, err)
			return
		}
		w.WriteHeader(http.StatusCreated)

	case http.MethodDelete:
		if name == "" {
			yuError(w, http.StatusBadRequest, "group name required")
			return
		}
		// 先移除所有成员，再删组
		desc, err := mc.GetGroupDescription(r.Context(), name)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		if len(desc.Members) > 0 {
			if err := mc.UpdateGroupMembers(r.Context(), madmin.GroupAddRemove{
				Group:    name,
				Members:  desc.Members,
				IsRemove: true,
			}); err != nil {
				yuAdminError(w, err)
				return
			}
		}
		// 删除空组（再次调用 UpdateGroupMembers，Members 为空且 IsRemove=true）
		if err := mc.UpdateGroupMembers(r.Context(), madmin.GroupAddRemove{
			Group:    name,
			Members:  []string{},
			IsRemove: true,
		}); err != nil {
			yuAdminError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func yuGroupMembers(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient, name string) {
	if name == "" {
		yuError(w, http.StatusBadRequest, "group name required")
		return
	}
	var req madmin.GroupAddRemove
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		yuError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Group = name
	if err := mc.UpdateGroupMembers(r.Context(), req); err != nil {
		yuAdminError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func yuGroupStatus(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient, name string) {
	if name == "" {
		yuError(w, http.StatusBadRequest, "group name required")
		return
	}
	var req struct{ Status string }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		yuError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	status := madmin.GroupEnabled
	if req.Status == "disabled" {
		status = madmin.GroupDisabled
	}
	if err := mc.SetGroupStatus(r.Context(), name, status); err != nil {
		yuAdminError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

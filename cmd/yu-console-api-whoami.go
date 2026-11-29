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
	"bytes"
	"net/http"

	"github.com/minio/madmin-go/v3"
	"github.com/minio/pkg/v3/policy"
)

type yuWhoamiBucket struct {
	Name    string `json:"name"`
	Size    uint64 `json:"size"`
	Objects uint64 `json:"objects"`
	Read    bool   `json:"read"`
	Write   bool   `json:"write"`
}

type yuWhoami struct {
	AccessKey string           `json:"accessKey"`
	IsAdmin   bool             `json:"isAdmin"`
	IsRoot    bool             `json:"isRoot"`
	Buckets   []yuWhoamiBucket `json:"buckets"`
}

// yuPolicyIsAdmin 判断生效策略是否具备用户管理权限（等同 consoleAdmin 级别）
func yuPolicyIsAdmin(policyJSON []byte) bool {
	if len(policyJSON) == 0 {
		return false
	}
	p, err := policy.ParseConfig(bytes.NewReader(policyJSON))
	if err != nil {
		return false
	}
	return p.IsAllowed(policy.Args{
		Action:          policy.CreateUserAdminAction,
		ConditionValues: map[string][]string{},
	})
}

// GET /api/v1/yu/whoami
func yuHandleWhoami(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	if r.Method != http.MethodGet {
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	info, err := mc.AccountInfo(r.Context(), madmin.AccountOpts{})
	if err != nil {
		yuAdminError(w, err)
		return
	}
	isRoot := info.AccountName == globalActiveCred.AccessKey
	resp := yuWhoami{
		AccessKey: info.AccountName,
		IsRoot:    isRoot,
		IsAdmin:   isRoot || yuPolicyIsAdmin(info.Policy),
		Buckets:   make([]yuWhoamiBucket, 0, len(info.Buckets)),
	}
	for _, b := range info.Buckets {
		resp.Buckets = append(resp.Buckets, yuWhoamiBucket{
			Name:    b.Name,
			Size:    b.Size,
			Objects: b.Objects,
			Read:    b.Access.Read,
			Write:   b.Access.Write,
		})
	}
	yuJSON(w, http.StatusOK, resp)
}

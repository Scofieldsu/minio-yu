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

// POST /api/v1/yu/policies/attach   {policies, user/group}
// POST /api/v1/yu/policies/detach   {policies, user/group}
func yuHandlePolicyAttach(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	if r.Method != http.MethodPost {
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req madmin.PolicyAssociationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		yuError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.Policies) == 0 || (req.User == "" && req.Group == "") {
		yuError(w, http.StatusBadRequest, "policies and (user or group) required")
		return
	}
	var resp madmin.PolicyAssociationResp
	var err error
	if r.URL.Path == "/api/v1/yu/policies/attach" {
		resp, err = mc.AttachPolicy(r.Context(), req)
	} else {
		resp, err = mc.DetachPolicy(r.Context(), req)
	}
	if err != nil {
		yuAdminError(w, err)
		return
	}
	yuJSON(w, http.StatusOK, resp)
}

// GET /api/v1/yu/policies/:name/entities → {UserPolicyMappings, GroupPolicyMappings}
func yuPolicyEntities(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient, policyName string) {
	query := madmin.PolicyEntitiesQuery{Policy: []string{policyName}}
	result, err := mc.GetPolicyEntities(r.Context(), query)
	if err != nil {
		yuAdminError(w, err)
		return
	}
	yuJSON(w, http.StatusOK, result)
}

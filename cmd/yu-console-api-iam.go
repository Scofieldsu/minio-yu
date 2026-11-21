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

// --- Policies ---

func yuHandlePolicies(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	name := yuName(r, "/api/v1/yu/policies")

	switch r.Method {
	case http.MethodGet:
		if name == "" {
			policies, err := mc.ListCannedPolicies(r.Context())
			if err != nil {
				yuError(w, http.StatusInternalServerError, err.Error())
				return
			}
			yuJSON(w, http.StatusOK, policies)
		} else {
			policy, err := mc.InfoCannedPolicyV2(r.Context(), name)
			if err != nil {
				yuError(w, http.StatusNotFound, err.Error())
				return
			}
			yuJSON(w, http.StatusOK, policy)
		}

	case http.MethodPost:
		var req struct {
			Name   string          `json:"name"`
			Policy json.RawMessage `json:"policy"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" {
			yuError(w, http.StatusBadRequest, "policy name required")
			return
		}
		if err := mc.AddCannedPolicy(r.Context(), req.Name, req.Policy); err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusCreated)

	case http.MethodPut:
		if name == "" {
			yuError(w, http.StatusBadRequest, "policy name required")
			return
		}
		var req struct {
			Policy json.RawMessage `json:"policy"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		// MinIO: re-applying AddCannedPolicy with same name overwrites
		if err := mc.AddCannedPolicy(r.Context(), name, req.Policy); err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusOK)

	case http.MethodDelete:
		if name == "" {
			yuError(w, http.StatusBadRequest, "policy name required")
			return
		}
		if err := mc.RemoveCannedPolicy(r.Context(), name); err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// --- Policy attachment: POST /api/v1/yu/policies/attach ---
// Body: {"policies":["readwrite"],"user":"alice"} OR {"policies":["readwrite"],"group":"devs"}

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
	resp, err := mc.AttachPolicy(r.Context(), req)
	if err != nil {
		yuError(w, http.StatusInternalServerError, err.Error())
		return
	}
	yuJSON(w, http.StatusOK, resp)
}

// --- Access Keys (Service Accounts) ---
// GET  /api/v1/yu/access-keys?user=alice   list service accounts for user
// POST /api/v1/yu/access-keys              create service account
// DELETE /api/v1/yu/access-keys/:key       delete service account

func yuHandleAccessKeys(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	name := yuName(r, "/api/v1/yu/access-keys")

	switch r.Method {
	case http.MethodGet:
		user := r.URL.Query().Get("user")
		resp, err := mc.ListServiceAccounts(r.Context(), user)
		if err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		yuJSON(w, http.StatusOK, resp)

	case http.MethodPost:
		var opts madmin.AddServiceAccountReq
		if err := json.NewDecoder(r.Body).Decode(&opts); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		creds, err := mc.AddServiceAccount(r.Context(), opts)
		if err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		yuJSON(w, http.StatusCreated, creds)

	case http.MethodDelete:
		if name == "" {
			yuError(w, http.StatusBadRequest, "access key required")
			return
		}
		if err := mc.DeleteServiceAccount(r.Context(), name); err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// --- Config ---
// GET  /api/v1/yu/config?key=region   get config KV (empty key = all)
// PUT  /api/v1/yu/config              set config KV

func yuHandleConfig(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	switch r.Method {
	case http.MethodGet:
		key := r.URL.Query().Get("key")
		data, err := mc.GetConfigKV(r.Context(), key)
		if err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"config": string(data)})

	case http.MethodPut:
		var req struct {
			KV string `json:"kv"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		restart, err := mc.SetConfigKV(r.Context(), req.KV)
		if err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		yuJSON(w, http.StatusOK, map[string]bool{"restart": restart})

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// yuHandleGroups 处理组管理请求
func yuHandleGroups(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	name := yuName(r, "/api/v1/yu/groups")
	isMembersUpdate := strings.HasSuffix(name, "/members")
	name = strings.TrimSuffix(name, "/members")

	switch r.Method {
	case http.MethodGet:
		if name == "" {
			groups, err := mc.ListGroups(r.Context())
			if err != nil {
				yuError(w, http.StatusInternalServerError, err.Error())
				return
			}
			yuJSON(w, http.StatusOK, groups)
		} else {
			group, err := mc.GetGroupDescription(r.Context(), name)
			if err != nil {
				yuError(w, http.StatusNotFound, err.Error())
				return
			}
			yuJSON(w, http.StatusOK, group)
		}

	case http.MethodPost:
		var req struct {
			Name    string   `json:"name"`
			Members []string `json:"members"`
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
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusCreated)

	case http.MethodPut:
		if name == "" || !isMembersUpdate {
			yuError(w, http.StatusBadRequest, "use PUT /api/v1/yu/groups/:name/members to update members")
			return
		}
		var req struct {
			Members  []string `json:"members"`
			IsRemove bool     `json:"isRemove"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := mc.UpdateGroupMembers(r.Context(), madmin.GroupAddRemove{
			Group:    name,
			Members:  req.Members,
			IsRemove: req.IsRemove,
		}); err != nil {
			yuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusOK)

	case http.MethodDelete:
		if name == "" {
			yuError(w, http.StatusBadRequest, "group name required")
			return
		}
		// MinIO removes the group automatically when all members are removed
		desc, err := mc.GetGroupDescription(r.Context(), name)
		if err != nil {
			yuError(w, http.StatusNotFound, err.Error())
			return
		}
		if len(desc.Members) > 0 {
			if err := mc.UpdateGroupMembers(r.Context(), madmin.GroupAddRemove{
				Group:    name,
				Members:  desc.Members,
				IsRemove: true,
			}); err != nil {
				yuError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

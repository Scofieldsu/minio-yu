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
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/minio/madmin-go/v3"
)

var yuConfigIdent = regexp.MustCompile(`^[a-z0-9_]+$`)

// yuConfigSubsys 是单个子系统的配置 + 帮助说明
type yuConfigSubsys struct {
	SubSys  string                `json:"subSys"`
	Help    madmin.Help           `json:"help"`
	Targets []madmin.SubsysConfig `json:"targets"`
}

// GET    /api/v1/yu/config                 子系统列表（来自 help）
// GET    /api/v1/yu/config/:subsys         当前配置 + 每个 key 的说明
// PUT    /api/v1/yu/config/:subsys         {target, kv:{key:value}} → {restart}
// DELETE /api/v1/yu/config/:subsys?target= 恢复默认 → {restart}
func yuHandleConfig(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	subSys := yuName(r, "/api/v1/yu/config")
	if subSys != "" && !yuConfigIdent.MatchString(subSys) {
		yuError(w, http.StatusBadRequest, "invalid subsystem")
		return
	}

	switch r.Method {
	case http.MethodGet:
		if subSys == "" {
			help, err := mc.HelpConfigKV(r.Context(), "", "", false)
			if err != nil {
				yuAdminError(w, err)
				return
			}
			sort.Slice(help.KeysHelp, func(i, j int) bool { return help.KeysHelp[i].Key < help.KeysHelp[j].Key })
			yuJSON(w, http.StatusOK, help.KeysHelp)
			return
		}
		help, err := mc.HelpConfigKV(r.Context(), subSys, "", false)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		raw, err := mc.GetConfigKV(r.Context(), subSys)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		targets, err := madmin.ParseServerConfigOutput(string(raw))
		if err != nil {
			yuError(w, http.StatusInternalServerError, "parse config: "+err.Error())
			return
		}
		yuJSON(w, http.StatusOK, yuConfigSubsys{SubSys: subSys, Help: help, Targets: targets})

	case http.MethodPut:
		if subSys == "" {
			yuError(w, http.StatusBadRequest, "subsystem required")
			return
		}
		var req struct {
			Target string            `json:"target"`
			KV     map[string]string `json:"kv"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			yuError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		line, err := yuBuildConfigLine(subSys, req.Target, req.KV)
		if err != nil {
			yuError(w, http.StatusBadRequest, err.Error())
			return
		}
		restart, err := mc.SetConfigKV(r.Context(), line)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		yuJSON(w, http.StatusOK, map[string]bool{"restart": restart})

	case http.MethodDelete:
		if subSys == "" {
			yuError(w, http.StatusBadRequest, "subsystem required")
			return
		}
		key := subSys
		if t := r.URL.Query().Get("target"); t != "" {
			if !yuConfigIdent.MatchString(t) {
				yuError(w, http.StatusBadRequest, "invalid target")
				return
			}
			key += ":" + t
		}
		restart, err := mc.DelConfigKV(r.Context(), key)
		if err != nil {
			yuAdminError(w, err)
			return
		}
		yuJSON(w, http.StatusOK, map[string]bool{"restart": restart})

	default:
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// yuBuildConfigLine 生成 `subsys[:target] key="value" ...`，拒绝会破坏 KV 语法的输入
func yuBuildConfigLine(subSys, target string, kv map[string]string) (string, error) {
	if len(kv) == 0 {
		return "", fmt.Errorf("kv required")
	}
	var b strings.Builder
	b.WriteString(subSys)
	if target != "" {
		if !yuConfigIdent.MatchString(target) {
			return "", fmt.Errorf("invalid target")
		}
		b.WriteString(":" + target)
	}
	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := kv[k]
		if !yuConfigIdent.MatchString(k) {
			return "", fmt.Errorf("invalid key %q", k)
		}
		if strings.ContainsAny(v, "\"\n\r") {
			return "", fmt.Errorf("value of %q must not contain quotes or newlines", k)
		}
		fmt.Fprintf(&b, " %s=%q", k, v)
	}
	return b.String(), nil
}

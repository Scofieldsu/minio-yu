// Copyright (c) 2015-2026 MinIO, Inc.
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

package config

import (
	"net"
	"strconv"
	"strings"
)

// Fields 是配置页表单（JSON 字段名与前端一致）。
type Fields struct {
	WebPort     int    `json:"web_port"`
	S3Port      int    `json:"s3_port"`
	LAN         bool   `json:"lan"`
	Volumes     string `json:"volumes"`
	AutoRestart bool   `json:"auto_restart"`
	OpenBrowser bool   `json:"open_browser"`
	TrashDays   int    `json:"trash_retention_days"`
	AuditDays   int    `json:"audit_retention_days"`
	LogMaxMB    int    `json:"log_max_mb"`
}

var fieldNames = map[string]string{
	KeyRootUser:     "user",
	KeyRootPassword: "password",
	KeyWebAddress:   "web_port",
	KeyAPIAddress:   "s3_port",
	KeyVolumes:      "volumes",
	KeyAutoRestart:  "auto_restart",
	KeyOpenBrowser:  "open_browser",
	KeyTrashDays:    "trash_retention_days",
	KeyAuditDays:    "audit_retention_days",
	KeyLogMaxMB:     "log_max_mb",
}

// FieldName 返回配置键对应的表单字段名。
func FieldName(key string) string { return fieldNames[key] }

// restartKeys 修改后需要重启 minio（或换监听地址）才生效。
var restartKeys = map[string]bool{
	KeyWebAddress: true, KeyAPIAddress: true, KeyVolumes: true, KeyTrashDays: true, KeyAuditDays: true,
}

// RestartRequired 报告改动的键里是否有需要重启才生效的。
func RestartRequired(changed []string) bool {
	for _, k := range changed {
		if restartKeys[k] {
			return true
		}
	}
	return false
}

// Fields 读出当前表单值。是否允许局域网访问以 Web 地址是否绑定回环为准。
func (c *Config) Fields() Fields {
	c.mu.RLock()
	defer c.mu.RUnlock()
	webHost, webPort := splitAddr(c.getLocked(KeyWebAddress))
	_, apiPort := splitAddr(c.getLocked(KeyAPIAddress))
	atoi := func(k string) int {
		n, _ := strconv.Atoi(c.getLocked(k))
		return n
	}
	boolOf := func(k string) bool {
		b, _ := parseBool(c.getLocked(k))
		return b
	}
	return Fields{
		WebPort:     webPort,
		S3Port:      apiPort,
		LAN:         !IsLoopbackHost(webHost),
		Volumes:     c.getLocked(KeyVolumes),
		AutoRestart: boolOf(KeyAutoRestart),
		OpenBrowser: boolOf(KeyOpenBrowser),
		TrashDays:   atoi(KeyTrashDays),
		AuditDays:   atoi(KeyAuditDays),
		LogMaxMB:    atoi(KeyLogMaxMB),
	}
}

// Updates 把表单值换算成配置键。局域网开关作用于 Web 与 S3 两个地址：
// 关闭时绑定 127.0.0.1；打开时回环地址改为 0.0.0.0，用户手填的其他主机保持不变。
func (c *Config) Updates(f Fields) map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return map[string]string{
		KeyWebAddress:  joinAddr(c.getLocked(KeyWebAddress), f.LAN, f.WebPort),
		KeyAPIAddress:  joinAddr(c.getLocked(KeyAPIAddress), f.LAN, f.S3Port),
		KeyVolumes:     strings.TrimSpace(f.Volumes),
		KeyAutoRestart: strconv.FormatBool(f.AutoRestart),
		KeyOpenBrowser: strconv.FormatBool(f.OpenBrowser),
		KeyTrashDays:   strconv.Itoa(f.TrashDays),
		KeyAuditDays:   strconv.Itoa(f.AuditDays),
		KeyLogMaxMB:    strconv.Itoa(f.LogMaxMB),
	}
}

// ListenAddress 按局域网开关生成监听地址。
func ListenAddress(lan bool, port int) string {
	host := "127.0.0.1"
	if lan {
		host = "0.0.0.0"
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func joinAddr(old string, lan bool, port int) string {
	host, _ := splitAddr(old)
	switch {
	case lan && IsLoopbackHost(host):
		host = "0.0.0.0"
	case !lan && !IsLoopbackHost(host):
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func splitAddr(addr string) (string, int) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return "", 0
	}
	port, _ := strconv.Atoi(portStr)
	return host, port
}

// IsLoopbackHost 判断监听主机是否只在本机可达。空主机与 0.0.0.0 表示所有网卡。
func IsLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

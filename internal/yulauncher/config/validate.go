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
	"fmt"
	"net"
	"strconv"
	"strings"
)

// FieldError 指明哪个配置键不合法，便于前端定位到表单项。
type FieldError struct {
	Key string
	Msg string
}

func (e *FieldError) Error() string { return e.Msg }

func fieldErr(key, format string, args ...any) *FieldError {
	return &FieldError{Key: key, Msg: fmt.Sprintf(format, args...)}
}

// MinIO 对 root 账号的长度要求（internal/auth）。
const (
	minUserLen     = 3
	minPasswordLen = 8
	maxPasswordLen = 40
)

// Validate 校验配置，返回第一个错误（*FieldError）。
func (c *Config) Validate() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.validateLocked()
}

func (c *Config) validateLocked() error {
	if err := ValidateUser(c.getLocked(KeyRootUser)); err != nil {
		return err
	}
	if err := ValidatePassword(c.getLocked(KeyRootPassword)); err != nil {
		return err
	}
	apiPort, err := addressPort(KeyAPIAddress, "S3 地址", c.getLocked(KeyAPIAddress))
	if err != nil {
		return err
	}
	webPort, err := addressPort(KeyWebAddress, "Web 地址", c.getLocked(KeyWebAddress))
	if err != nil {
		return err
	}
	if apiPort == webPort {
		return fieldErr(KeyWebAddress, "Web 端口与 S3 端口不能相同")
	}
	if strings.TrimSpace(c.getLocked(KeyVolumes)) == "" {
		return fieldErr(KeyVolumes, "数据目录不能为空")
	}
	for _, r := range []struct {
		key, name string
		min, max  int
	}{
		{KeyTrashDays, "回收站保留天数", 1, 3650},
		{KeyAuditDays, "操作记录保留天数", 1, 3650},
		{KeyLogMaxMB, "日志滚动大小", 1, 1024},
	} {
		n, err := strconv.Atoi(c.getLocked(r.key))
		if err != nil || n < r.min || n > r.max {
			return fieldErr(r.key, "%s需为 %d–%d 的整数", r.name, r.min, r.max)
		}
	}
	for _, k := range []string{KeyAutoRestart, KeyOpenBrowser} {
		if _, err := parseBool(c.getLocked(k)); err != nil {
			return fieldErr(k, "%s: %v", k, err)
		}
	}
	return nil
}

// ValidateUser 校验管理员账号。
func ValidateUser(u string) error {
	switch {
	case u == "":
		return fieldErr(KeyRootUser, "管理员账号不能为空")
	case len(u) < minUserLen:
		return fieldErr(KeyRootUser, "管理员账号至少 %d 位", minUserLen)
	case strings.ContainsAny(u, " \t\"'="):
		return fieldErr(KeyRootUser, "管理员账号不能包含空格、引号或等号")
	}
	return nil
}

// ValidatePassword 校验管理员密码。
func ValidatePassword(p string) error {
	switch {
	case p == "":
		return fieldErr(KeyRootPassword, "管理员密码不能为空")
	case len(p) < minPasswordLen:
		return fieldErr(KeyRootPassword, "管理员密码至少 %d 位", minPasswordLen)
	case len(p) > maxPasswordLen:
		return fieldErr(KeyRootPassword, "管理员密码最多 %d 位", maxPasswordLen)
	case strings.ContainsAny(p, " \t\"'"):
		return fieldErr(KeyRootPassword, "管理员密码不能包含空格或引号")
	}
	return nil
}

func addressPort(key, name, addr string) (int, error) {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return 0, fieldErr(key, "%s格式应为 主机:端口", name)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return 0, fieldErr(key, "%s的端口需在 1–65535 之间", name)
	}
	return port, nil
}

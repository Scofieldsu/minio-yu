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
	"os"
	"path/filepath"
	"strings"
)

// Initial 是初始化向导收集的初始值。
type Initial struct {
	User       string
	Password   string
	Volumes    string
	WebAddress string
	APIAddress string
}

const template = `# MinIO Yu 配置文件（初始化时生成）
# 可在控制台「系统 → 配置」中修改；手工编辑后需重启服务生效

# === 管理员账号 ===
%s
%s

# === 地址与数据 ===
# 唯一网址：控制台、服务管理都在这里
%s
# S3 API（供 mc / SDK 使用）
%s
# 数据目录，相对路径以本文件所在目录为基准
%s

# === 启动器 ===
%s
%s
%s

# === 文件存储 ===
%s
%s

# === 可选 ===
# MINIO_REGION_NAME=us-east-1
`

// Create 用初始值写出带注释的配置文件。文件已存在或初始值不合法时返回错误。
func Create(path string, in Initial) error {
	c := &Config{Path: path, BaseDir: filepath.Dir(path), env: map[string]string{
		KeyRootUser:     in.User,
		KeyRootPassword: in.Password,
		KeyVolumes:      strings.TrimSpace(in.Volumes),
		KeyWebAddress:   in.WebAddress,
		KeyAPIAddress:   in.APIAddress,
	}}
	if err := c.validateLocked(); err != nil {
		return err
	}
	line := func(k string) string { return formatLine(k, c.getLocked(k)) }
	content := fmt.Sprintf(template,
		line(KeyRootUser), line(KeyRootPassword),
		line(KeyWebAddress), line(KeyAPIAddress), line(KeyVolumes),
		line(KeyAutoRestart), line(KeyOpenBrowser), line(KeyLogMaxMB),
		line(KeyTrashDays), line(KeyAuditDays),
	)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	return f.Close()
}

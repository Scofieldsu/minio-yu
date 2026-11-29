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

package yulauncher

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/minio/minio/internal/yulauncher/config"
)

// InstanceProbe 报告 webAddr 上是否有启动器在运行及其运行方式。
type InstanceProbe func(webAddr string) (mode string, running bool)

// PasswdResult 是 ResetPassword 的结果。
type PasswdResult struct {
	// ServiceRunning 表示系统服务正在运行，需要重启服务新密码才生效。
	ServiceRunning bool
}

func probeLauncher(webAddr string) (string, bool) {
	_, mode, ok := launcherInfo(webAddr)
	return mode, ok
}

// ResetPassword 修改 home 下 config.env 中的管理员密码。
// 桌面 / 前台实例在运行时拒绝修改：它内存里的旧配置会在下次保存时覆盖新密码。
func ResetPassword(home, password string, probe InstanceProbe) (PasswdResult, error) {
	cfgPath := filepath.Join(home, "config.env")
	if _, err := os.Stat(cfgPath); errors.Is(err, os.ErrNotExist) {
		return PasswdResult{}, fmt.Errorf("尚未初始化（找不到 %s）", cfgPath)
	}
	if err := config.ValidatePassword(password); err != nil {
		return PasswdResult{}, err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return PasswdResult{}, err
	}
	mode, running := probe(cfg.Get(config.KeyWebAddress))
	if running && mode != ModeService {
		return PasswdResult{}, errors.New("minio-yu 正在运行（桌面或前台模式），请先退出程序再重置密码")
	}
	if err := cfg.Update(map[string]string{config.KeyRootPassword: password}); err != nil {
		return PasswdResult{}, err
	}
	return PasswdResult{ServiceRunning: running}, nil
}

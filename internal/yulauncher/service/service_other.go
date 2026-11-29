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

//go:build !windows && !linux

package service

import (
	"time"
)

// Supported 报告当前系统是否支持系统服务。
func Supported() bool { return false }

// Query 在不支持的系统上总是返回未安装。
func (m *Manager) Query() (State, error) { return State{}, nil }

// SetAutostart 在不支持的系统上不可用。
func (m *Manager) SetAutostart(bool) error { return ErrUnsupported }

// IsElevated 在不支持的系统上总是 false。
func IsElevated() bool { return false }

// RunElevated 在不支持的系统上不可用。
func RunElevated(string, []string, string) error { return ErrUnsupported }

// KillPID 在不支持的系统上不做任何事。
func KillPID(int) error { return nil }

// WaitPID 在不支持的系统上立即返回。
func WaitPID(int, time.Duration) error { return nil }

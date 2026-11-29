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

//go:build !windows

package tray

import "sync"

var (
	quitCh   = make(chan struct{})
	quitOnce sync.Once
)

// Run 在没有托盘实现的系统上只阻塞到 Quit。
func Run(Controller, string) { <-quitCh }

// Quit 使 Run 返回。
func Quit() { quitOnce.Do(func() { close(quitCh) }) }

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

package tray

import (
	"runtime"
	"testing"
	"time"
)

type idleController struct{}

func (idleController) State() State      { return State{Phase: PhaseStopped} }
func (idleController) OpenConsole()      {}
func (idleController) StartService()     {}
func (idleController) StopService()      {}
func (idleController) RestartService()   {}
func (idleController) SetAutostart(bool) {}
func (idleController) Quit()             {}

// 无论通知区域是否允许添加图标（无桌面会话、被系统拒绝时托盘永远不会就绪），Quit 都必须让 Run 返回。
func TestQuitEndsRun(t *testing.T) {
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		Run(idleController{}, "en")
		close(done)
	}()
	time.Sleep(500 * time.Millisecond)
	Quit()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after Quit")
	}
}

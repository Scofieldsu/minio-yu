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

//go:build windows

package service

import (
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestQueryMissingService(t *testing.T) {
	m := New(`C:\x.exe`, `C:\`)
	m.Name = "minio-yu-test-does-not-exist"
	st, err := m.Query()
	if err != nil {
		t.Fatal(err)
	}
	if st.Installed || st.Running || st.Autostart {
		t.Fatalf("state = %+v", st)
	}
	if err := m.SetAutostart(true); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("SetAutostart = %v, want ErrNotInstalled", err)
	}
}

// 只读查询系统自带服务，不需要管理员权限。
func TestQueryBuiltinService(t *testing.T) {
	m := New(`C:\x.exe`, `C:\`)
	m.Name = "EventLog"
	st, err := m.Query()
	if err != nil {
		t.Fatal(err)
	}
	if !st.Installed || !st.Running || !st.Autostart {
		t.Fatalf("EventLog state = %+v", st)
	}
}

func TestWaitPID(t *testing.T) {
	cmd := exec.Command(os.Getenv("ComSpec"), "/c", "ping -n 2 127.0.0.1 >nul")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go cmd.Wait()
	if err := WaitPID(cmd.Process.Pid, 100*time.Millisecond); err == nil {
		t.Fatal("WaitPID should time out while the process runs")
	}
	if err := WaitPID(cmd.Process.Pid, 10*time.Second); err != nil {
		t.Fatalf("WaitPID = %v", err)
	}
	if err := WaitPID(cmd.Process.Pid, time.Second); err != nil {
		t.Fatalf("WaitPID on exited process = %v", err)
	}
}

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

package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestJobKillsChildOnClose(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	ln := "127.0.0.1:0"
	cmd := exec.Command(exe, "-test.run=^$")
	cmd.Env = append(os.Environ(), "YU_TEST_CHILD=serve", "MINIO_CONSOLE_ADDRESS="+ln,
		"YU_TEST_STOP="+filepath.Join(dir, "never"))
	setProcAttr(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()

	job, err := newKillOnCloseJob()
	if err != nil {
		t.Fatal(err)
	}
	if err := assignToJob(job, cmd.Process.Pid); err != nil {
		cmd.Process.Kill()
		t.Fatal(err)
	}
	select {
	case <-done:
		t.Fatal("child exited before job was closed")
	case <-time.After(300 * time.Millisecond):
	}
	windows.CloseHandle(job)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		t.Fatal("child survived job close")
	}
}

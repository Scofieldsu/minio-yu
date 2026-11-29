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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/minio/minio/internal/yulauncher/config"
)

func newPasswdHome(t *testing.T) (home, cfgPath string) {
	t.Helper()
	home = t.TempDir()
	cfgPath = filepath.Join(home, "config.env")
	err := config.Create(cfgPath, config.Initial{
		User: "admin", Password: "OldPassw0rd", Volumes: "./data",
		WebAddress: "127.0.0.1:9251", APIAddress: "127.0.0.1:9250",
	})
	if err != nil {
		t.Fatal(err)
	}
	return home, cfgPath
}

func probeReturning(mode string, running bool) InstanceProbe {
	return func(string) (string, bool) { return mode, running }
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestResetPasswordWritesNewPassword(t *testing.T) {
	home, cfgPath := newPasswdHome(t)
	before := readFile(t, cfgPath)
	var probed string
	res, err := ResetPassword(home, "NewPassw0rd", func(addr string) (string, bool) {
		probed = addr
		return "", false
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ServiceRunning {
		t.Fatal("nothing is running")
	}
	if probed != "127.0.0.1:9251" {
		t.Fatalf("probed %q, want the configured web address", probed)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Get(config.KeyRootPassword); got != "NewPassw0rd" {
		t.Fatalf("password = %q", got)
	}
	after := readFile(t, cfgPath)
	if strings.Replace(before, "OldPassw0rd", "NewPassw0rd", 1) != after {
		t.Fatalf("only the password line should change:\n--- before\n%s\n--- after\n%s", before, after)
	}
}

func TestResetPasswordWithServiceRunning(t *testing.T) {
	home, cfgPath := newPasswdHome(t)
	res, err := ResetPassword(home, "NewPassw0rd", probeReturning(ModeService, true))
	if err != nil {
		t.Fatal(err)
	}
	if !res.ServiceRunning {
		t.Fatal("ServiceRunning should be reported so the caller restarts the service")
	}
	if !strings.Contains(readFile(t, cfgPath), "NewPassw0rd") {
		t.Fatal("password not written")
	}
}

func TestResetPasswordRefusesWhileInstanceRunning(t *testing.T) {
	for _, mode := range []string{ModeDesktop, ModeForeground} {
		home, cfgPath := newPasswdHome(t)
		before := readFile(t, cfgPath)
		if _, err := ResetPassword(home, "NewPassw0rd", probeReturning(mode, true)); err == nil {
			t.Fatalf("%s instance running: expected an error", mode)
		}
		if readFile(t, cfgPath) != before {
			t.Fatalf("%s instance running: config must not change", mode)
		}
	}
}

func TestResetPasswordRejectsInvalidPassword(t *testing.T) {
	home, cfgPath := newPasswdHome(t)
	before := readFile(t, cfgPath)
	for _, p := range []string{"", "short", "has space1", `quo"te123`} {
		if _, err := ResetPassword(home, p, probeReturning("", false)); err == nil {
			t.Fatalf("password %q: expected an error", p)
		}
	}
	if readFile(t, cfgPath) != before {
		t.Fatal("config must not change")
	}
}

func TestResetPasswordNotInitialized(t *testing.T) {
	if _, err := ResetPassword(t.TempDir(), "NewPassw0rd", probeReturning("", false)); err == nil {
		t.Fatal("expected an error without config.env")
	}
}

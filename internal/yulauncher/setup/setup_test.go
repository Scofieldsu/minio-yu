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

package setup

import (
	"bufio"
	"bytes"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/minio/minio/internal/yulauncher/config"
)

func testEnv(t *testing.T, busy ...int) Env {
	t.Helper()
	return Env{
		Home:           t.TempDir(),
		CurrentWebPort: 9001,
		PortFree: func(p int) bool {
			for _, b := range busy {
				if p == b {
					return false
				}
			}
			return true
		},
	}
}

func goodRequest() Request {
	return Request{User: "admin", Password: "secret123", Volumes: "./data", WebPort: 9001, S3Port: 9000, LAN: true}
}

func TestDefaultsSkipBusyPorts(t *testing.T) {
	env := testEnv(t, 9000, 9001, 9002)
	env.CurrentWebPort = 9002 // 初始化模式下 Web 入口自己占着 9002
	d := env.Defaults()
	if d.WebPort != 9002 {
		t.Fatalf("web port = %d, want current listener 9002", d.WebPort)
	}
	if d.S3Port != 9003 {
		t.Fatalf("s3 port = %d, want 9003", d.S3Port)
	}
	if d.User != "admin" || d.Volumes != "./data" || !d.LAN || d.Autostart {
		t.Fatalf("defaults = %+v", d)
	}
	if d.VolumesResolved != filepath.Join(env.Home, "data") || !d.HomeWritable {
		t.Fatalf("volumes resolved = %q writable=%v", d.VolumesResolved, d.HomeWritable)
	}
}

func TestValidate(t *testing.T) {
	env := testEnv(t, 9100)
	init, err := env.Validate(goodRequest())
	if err != nil {
		t.Fatal(err)
	}
	want := config.Initial{User: "admin", Password: "secret123", Volumes: "./data",
		WebAddress: "0.0.0.0:9001", APIAddress: "0.0.0.0:9000"}
	if init != want {
		t.Fatalf("initial = %+v, want %+v", init, want)
	}
	if _, err := os.Stat(filepath.Join(env.Home, "data")); err != nil {
		t.Fatalf("data dir not created: %v", err)
	}

	req := goodRequest()
	req.LAN = false
	if init, _ := env.Validate(req); init.WebAddress != "127.0.0.1:9001" || init.APIAddress != "127.0.0.1:9000" {
		t.Fatalf("lan=false initial = %+v", init)
	}

	cases := []struct {
		name string
		mod  func(*Request)
		key  string
	}{
		{"short user", func(r *Request) { r.User = "ab" }, config.KeyRootUser},
		{"short password", func(r *Request) { r.Password = "short" }, config.KeyRootPassword},
		{"same ports", func(r *Request) { r.S3Port = 9001 }, config.KeyWebAddress},
		{"port range", func(r *Request) { r.S3Port = 70000 }, config.KeyAPIAddress},
		{"s3 busy", func(r *Request) { r.S3Port = 9100 }, config.KeyAPIAddress},
		{"web busy", func(r *Request) { r.WebPort = 9100 }, config.KeyWebAddress},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := goodRequest()
			tc.mod(&req)
			_, err := env.Validate(req)
			var fe *config.FieldError
			if !errors.As(err, &fe) || fe.Key != tc.key {
				t.Fatalf("Validate = %v, want FieldError for %s", err, tc.key)
			}
		})
	}
}

func TestValidateCurrentWebPortIsNotBusy(t *testing.T) {
	env := testEnv(t, 9001) // 9001 被 Web 入口自己占着
	if _, err := env.Validate(goodRequest()); err != nil {
		t.Fatalf("current listener port should be accepted: %v", err)
	}
}

func TestValidateUnwritable(t *testing.T) {
	env := testEnv(t)
	file := filepath.Join(env.Home, "file")
	os.WriteFile(file, nil, 0o600)

	req := goodRequest()
	req.Volumes = filepath.Join(file, "data") // 父路径是文件，无法创建
	var fe *config.FieldError
	if _, err := env.Validate(req); !errors.As(err, &fe) || fe.Key != config.KeyVolumes {
		t.Fatalf("unwritable volumes = %v", err)
	}

	env.Home = file
	if _, err := env.Validate(goodRequest()); !errors.As(err, &fe) || fe.Key != KeyHome {
		t.Fatalf("unwritable home = %v", err)
	}
}

func TestPortFreeDetectsListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	if PortFree(port) {
		t.Fatalf("port %d reported free while listening", port)
	}
	ln.Close()
	if runtime.GOOS != "windows" && !PortFree(port) {
		// Windows 上刚关闭的端口可能短暂保留，只在其他系统上断言
		t.Fatalf("port %d reported busy after close", port)
	}
}

func TestTerminalWizard(t *testing.T) {
	env := testEnv(t, 9000)
	// 依次：账号回车用默认、密码太短、重输密码两次、数据目录默认、Web 端口默认、S3 端口填被占的 9000 后改 9100、关闭局域网
	input := "\nshort\nsecret123\nsecret123\n\n\n9000\n9100\nn\n"
	in := bufio.NewReader(strings.NewReader(input))
	var out bytes.Buffer
	readSecret := func() (string, error) {
		s, err := in.ReadString('\n')
		return strings.TrimRight(s, "\r\n"), err
	}
	init, err := RunTerminal(in, &out, env, readSecret)
	if err != nil {
		t.Fatalf("RunTerminal: %v\n%s", err, out.String())
	}
	if init.User != "admin" || init.Password != "secret123" || init.APIAddress != "127.0.0.1:9100" ||
		init.WebAddress != "127.0.0.1:"+strconv.Itoa(env.CurrentWebPort) {
		t.Fatalf("initial = %+v\n%s", init, out.String())
	}
	if !strings.Contains(out.String(), "至少 8 位") || !strings.Contains(out.String(), "已被占用") {
		t.Fatalf("errors not shown:\n%s", out.String())
	}
}

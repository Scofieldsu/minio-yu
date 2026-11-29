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
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/minio/minio/internal/yulauncher/config"
)

// RunTerminal 在终端里逐项询问初始值（无桌面的 Linux 用），每项输入后立即校验，不通过就重问。
// readSecret 读取一行不回显的密码。
func RunTerminal(in *bufio.Reader, out io.Writer, env Env, readSecret func() (string, error)) (config.Initial, error) {
	d := env.Defaults()
	if !d.HomeWritable {
		return config.Initial{}, HomeError(env.Home)
	}
	fmt.Fprintln(out, "MinIO Yu 初始化（直接回车使用方括号中的默认值）")
	fail := func(err any) { fmt.Fprintf(out, "  ✗ %v\n", err) }
	ask := func(label, def string) (string, error) {
		fmt.Fprintf(out, "%s [%s]: ", label, def)
		line, err := in.ReadString('\n')
		if err != nil && line == "" {
			return "", err
		}
		if line = strings.TrimSpace(line); line == "" {
			return def, nil
		}
		return line, nil
	}
	askPort := func(label string, def int, check func(int) error) (int, error) {
		for {
			v, err := ask(label, strconv.Itoa(def))
			if err != nil {
				return 0, err
			}
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 65535 {
				fail("端口需在 1–65535 之间")
				continue
			}
			if err := check(n); err != nil {
				fail(err)
				continue
			}
			return n, nil
		}
	}

	var req Request
	for {
		v, err := ask("管理员账号", d.User)
		if err != nil {
			return config.Initial{}, err
		}
		if err := config.ValidateUser(v); err != nil {
			fail(err)
			continue
		}
		req.User = v
		break
	}
	for {
		fmt.Fprint(out, "管理员密码（8–40 位）: ")
		p, err := readSecret()
		fmt.Fprintln(out)
		if err != nil {
			return config.Initial{}, err
		}
		if err := config.ValidatePassword(p); err != nil {
			fail(err)
			continue
		}
		fmt.Fprint(out, "再次输入密码: ")
		p2, err := readSecret()
		fmt.Fprintln(out)
		if err != nil {
			return config.Initial{}, err
		}
		if p2 != p {
			fail("两次输入的密码不一致")
			continue
		}
		req.Password = p
		break
	}
	for {
		v, err := ask("数据目录", d.Volumes)
		if err != nil {
			return config.Initial{}, err
		}
		if _, err := env.checkVolumes(v); err != nil {
			fail(err)
			continue
		}
		req.Volumes = v
		break
	}
	var err error
	req.WebPort, err = askPort("Web 端口", d.WebPort, func(n int) error {
		if !env.webPortOK(n) {
			return fmt.Errorf("端口 %d 已被占用", n)
		}
		return nil
	})
	if err != nil {
		return config.Initial{}, err
	}
	s3Default := d.S3Port
	if s3Default == req.WebPort {
		s3Default = env.nextFree(defaultS3Port, func(p int) bool { return p != req.WebPort && env.s3PortOK(p) })
	}
	req.S3Port, err = askPort("S3 端口", s3Default, func(n int) error {
		switch {
		case n == req.WebPort:
			return fmt.Errorf("不能与 Web 端口相同")
		case !env.s3PortOK(n):
			return fmt.Errorf("端口 %d 已被占用", n)
		}
		return nil
	})
	if err != nil {
		return config.Initial{}, err
	}
	v, err := ask("允许局域网访问 (Y/n)", "Y")
	if err != nil {
		return config.Initial{}, err
	}
	req.LAN = !strings.HasPrefix(strings.ToLower(v), "n")
	return env.Validate(req)
}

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
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio/internal/yulauncher/config"
)

// KeyHome 是 home 目录不可写时 FieldError 使用的键。
const KeyHome = "YU_HOME"

const (
	defaultUser    = "admin"
	defaultVolumes = "./data"
	defaultWebPort = 9001
	defaultS3Port  = 9000
	portSearchSpan = 200
)

// Env 是计算默认值与校验所需的环境。
type Env struct {
	Home string
	// CurrentWebPort 是 Web 入口当前监听的端口（初始化模式下由自己占用，选它不算冲突）；终端向导为 0。
	CurrentWebPort   int
	ServiceSupported bool
	// PortFree 判断端口是否空闲，测试时替换；为空时用 PortFree。
	PortFree func(int) bool
}

func (e Env) portFree(p int) bool {
	if e.PortFree != nil {
		return e.PortFree(p)
	}
	return PortFree(p)
}

func (e Env) webPortOK(p int) bool { return p == e.CurrentWebPort || e.portFree(p) }

func (e Env) s3PortOK(p int) bool { return p != e.CurrentWebPort && e.portFree(p) }

// Defaults 返回向导默认值：端口只给出空闲的。
func (e Env) Defaults() Defaults {
	web := e.CurrentWebPort
	if web == 0 {
		web = e.nextFree(defaultWebPort, e.webPortOK)
	}
	s3 := e.nextFree(defaultS3Port, func(p int) bool { return p != web && e.s3PortOK(p) })
	return Defaults{
		User:             defaultUser,
		Volumes:          defaultVolumes,
		VolumesResolved:  config.ResolveIn(e.Home, defaultVolumes),
		WebPort:          web,
		S3Port:           s3,
		LAN:              true,
		Home:             e.Home,
		HomeWritable:     Writable(e.Home),
		ServiceSupported: e.ServiceSupported,
	}
}

func (e Env) nextFree(start int, ok func(int) bool) int {
	for p := start; p < start+portSearchSpan && p <= 65535; p++ {
		if ok(p) {
			return p
		}
	}
	return start
}

func fieldErr(key, format string, args ...any) *config.FieldError {
	return &config.FieldError{Key: key, Msg: fmt.Sprintf(format, args...)}
}

// HomeError 是 home 目录不可写时的提示。
func HomeError(home string) *config.FieldError {
	return fieldErr(KeyHome, "程序所在目录 %s 不可写，请把 minio-yu 移到有写权限的固定目录（如 D:\\minio-yu）后再运行", home)
}

// Validate 校验向导提交的字段并生成初始配置；数据目录不存在时会创建。
func (e Env) Validate(req Request) (config.Initial, error) {
	if !Writable(e.Home) {
		return config.Initial{}, HomeError(e.Home)
	}
	user := strings.TrimSpace(req.User)
	if err := config.ValidateUser(user); err != nil {
		return config.Initial{}, err
	}
	if err := config.ValidatePassword(req.Password); err != nil {
		return config.Initial{}, err
	}
	if err := checkPortRange(req.WebPort, config.KeyWebAddress, "Web"); err != nil {
		return config.Initial{}, err
	}
	if err := checkPortRange(req.S3Port, config.KeyAPIAddress, "S3"); err != nil {
		return config.Initial{}, err
	}
	if req.WebPort == req.S3Port {
		return config.Initial{}, fieldErr(config.KeyWebAddress, "Web 端口与 S3 端口不能相同")
	}
	if !e.webPortOK(req.WebPort) {
		return config.Initial{}, fieldErr(config.KeyWebAddress, "端口 %d 已被占用", req.WebPort)
	}
	if !e.s3PortOK(req.S3Port) {
		return config.Initial{}, fieldErr(config.KeyAPIAddress, "端口 %d 已被占用", req.S3Port)
	}
	vol, err := e.checkVolumes(req.Volumes)
	if err != nil {
		return config.Initial{}, err
	}
	return config.Initial{
		User:       user,
		Password:   req.Password,
		Volumes:    vol,
		WebAddress: config.ListenAddress(req.LAN, req.WebPort),
		APIAddress: config.ListenAddress(req.LAN, req.S3Port),
	}, nil
}

func (e Env) checkVolumes(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		v = defaultVolumes
	}
	if strings.ContainsAny(v, "{}") || strings.Contains(v, "://") {
		return "", fieldErr(config.KeyVolumes, "请填写单个目录")
	}
	if resolved := config.ResolveIn(e.Home, v); !Writable(resolved) {
		return "", fieldErr(config.KeyVolumes, "数据目录不可写: %s", resolved)
	}
	return v, nil
}

func checkPortRange(p int, key, name string) error {
	if p < 1 || p > 65535 {
		return fieldErr(key, "%s 端口需在 1–65535 之间", name)
	}
	return nil
}

// PortFree 报告端口是否空闲：能在 0.0.0.0 与 127.0.0.1 上监听，且本机没有程序在该端口上接受连接
// （Windows 上别的程序只监听 [::] 或 127.0.0.1 时，单靠试监听判断不出来）。
func PortFree(port int) bool {
	p := strconv.Itoa(port)
	for _, host := range []string{"0.0.0.0", "127.0.0.1"} {
		ln, err := net.Listen("tcp", net.JoinHostPort(host, p))
		if err != nil {
			return false
		}
		ln.Close()
	}
	for _, host := range []string{"127.0.0.1", "::1"} {
		if c, err := net.DialTimeout("tcp", net.JoinHostPort(host, p), 300*time.Millisecond); err == nil {
			c.Close()
			return false
		}
	}
	return true
}

// Writable 报告目录可写；不存在时尝试创建。
func Writable(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".yu-write-*")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

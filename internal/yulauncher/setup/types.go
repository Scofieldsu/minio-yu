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

// Package setup 实现首次运行的初始化：向导默认值、提交校验、终端向导。
package setup

// Request 是初始化向导提交的字段。
type Request struct {
	User      string `json:"user"`
	Password  string `json:"password"`
	Volumes   string `json:"volumes"`
	WebPort   int    `json:"web_port"`
	S3Port    int    `json:"s3_port"`
	LAN       bool   `json:"lan"`
	Autostart bool   `json:"autostart"`
}

// Defaults 是向导表单的默认值与环境信息。
type Defaults struct {
	User             string `json:"user"`
	Volumes          string `json:"volumes"`
	VolumesResolved  string `json:"volumes_resolved"`
	WebPort          int    `json:"web_port"`
	S3Port           int    `json:"s3_port"`
	LAN              bool   `json:"lan"`
	Autostart        bool   `json:"autostart"`
	Home             string `json:"home"`
	HomeWritable     bool   `json:"home_writable"`
	ServiceSupported bool   `json:"service_supported"`
	// LANIP 是本机局域网 IP（用于提示局域网访问地址），没有时为空。
	LANIP string `json:"lan_ip"`
}

// Result 是初始化完成后的结果。Switching 表示已发起切换到系统服务（开机自启）。
type Result struct {
	WebPort     int    `json:"web_port"`
	Switching   bool   `json:"switching"`
	SwitchError string `json:"switch_error,omitempty"`
}

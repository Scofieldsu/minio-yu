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

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
)

// 中文（简体）+ Unicode 代码页：UAC 提示框、任务管理器显示的“程序名”取自这张表的 FileDescription。
const (
	langZhCN    = 0x0804
	codepageUTF = 1200
)

var versionStrings = []struct{ key, value string }{
	{"CompanyName", "MinIO Yu"},
	{"FileDescription", "MinIO Yu 文件存储"},
	{"FileVersion", ""},
	{"InternalName", "minio-yu"},
	{"LegalCopyright", "GNU AGPLv3"},
	{"OriginalFilename", "minio-yu.exe"},
	{"ProductName", "MinIO Yu"},
	{"ProductVersion", ""},
}

// numericVersion 把 v1.2.3[-pre][+build] 转成四段数字；无法解析时返回全 0。
func numericVersion(v string) [4]uint16 {
	var out [4]uint16
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) > 4 {
		return [4]uint16{}
	}
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil {
			return [4]uint16{}
		}
		out[i] = uint16(n)
	}
	return out
}

// node 是版本资源的通用节点：wLength、wValueLength、wType、szKey、Value、Children。
type node struct {
	key      string
	text     bool
	valueLen uint16 // 文本值按 WCHAR 计数（含结尾 0），二进制值按字节计数
	value    []byte
	children []node
}

func utf16z(s string) []byte {
	u := append(utf16.Encode([]rune(s)), 0)
	b := make([]byte, 2*len(u))
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[2*i:], c)
	}
	return b
}

func pad4(b *bytes.Buffer) {
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
}

// bytes 输出节点；子节点从 4 字节边界开始，wLength 不含节点末尾的填充。
func (n node) bytes() []byte {
	var b bytes.Buffer
	b.Write(make([]byte, 6))
	b.Write(utf16z(n.key))
	pad4(&b)
	b.Write(n.value)
	for _, c := range n.children {
		pad4(&b)
		b.Write(c.bytes())
	}
	out := b.Bytes()
	binary.LittleEndian.PutUint16(out[0:], uint16(len(out)))
	binary.LittleEndian.PutUint16(out[2:], n.valueLen)
	if n.text {
		binary.LittleEndian.PutUint16(out[4:], 1)
	}
	return out
}

func textNode(key, value string) node {
	v := utf16z(value)
	return node{key: key, text: true, valueLen: uint16(len(v) / 2), value: v}
}

// versionInfo 生成 RT_VERSION 资源（VS_VERSIONINFO）。
func versionInfo(version string) []byte {
	nv := numericVersion(version)
	ms := uint32(nv[0])<<16 | uint32(nv[1])
	ls := uint32(nv[2])<<16 | uint32(nv[3])
	var flags uint32
	if strings.ContainsAny(version, "-+") || nv == ([4]uint16{}) {
		flags = 0x2 // VS_FF_PRERELEASE
	}
	fixed := make([]byte, 52)
	for i, v := range []uint32{
		0xFEEF04BD, // dwSignature
		0x00010000, // dwStrucVersion
		ms,         // dwFileVersionMS
		ls,         // dwFileVersionLS
		ms,         // dwProductVersionMS
		ls,         // dwProductVersionLS
		0x3F,       // dwFileFlagsMask
		flags,      // dwFileFlags
		0x00040004, // dwFileOS = VOS_NT_WINDOWS32
		0x1,        // dwFileType = VFT_APP
	} {
		binary.LittleEndian.PutUint32(fixed[4*i:], v)
	}

	var strs []node
	for _, s := range versionStrings {
		v := s.value
		if v == "" {
			v = version
		}
		strs = append(strs, textNode(s.key, v))
	}
	translation := make([]byte, 4)
	binary.LittleEndian.PutUint16(translation, langZhCN)
	binary.LittleEndian.PutUint16(translation[2:], codepageUTF)

	root := node{
		key:      "VS_VERSION_INFO",
		valueLen: uint16(len(fixed)),
		value:    fixed,
		children: []node{
			{key: "StringFileInfo", text: true, children: []node{
				{key: fmt.Sprintf("%04x%04x", langZhCN, codepageUTF), text: true, children: strs},
			}},
			{key: "VarFileInfo", text: true, children: []node{
				{key: "Translation", valueLen: uint16(len(translation)), value: translation},
			}},
		},
	}
	return root.bytes()
}

// manifest 生成应用清单：普通权限运行、高 DPI、新版通用控件（消息框样式）、声明支持 Windows 10/11。
func manifest(version string) []byte {
	nv := numericVersion(version)
	return []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="MinIO.Yu" version="%d.%d.%d.%d" processorArchitecture="*"/>
  <description>MinIO Yu</description>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    </application>
  </compatibility>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2, PerMonitor</dpiAwareness>
    </windowsSettings>
  </application>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
</assembly>
`, nv[0], nv[1], nv[2], nv[3]))
}

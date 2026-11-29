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
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestNumericVersion(t *testing.T) {
	cases := map[string][4]uint16{
		"v1.2.3":        {1, 2, 3, 0},
		"1.2.3":         {1, 2, 3, 0},
		"v1.2.3-rc.1":   {1, 2, 3, 0},
		"v1.2.3+build5": {1, 2, 3, 0},
		"v2.0":          {2, 0, 0, 0},
		"v1.2.3.4":      {1, 2, 3, 4},
		"dev-abc1234":   {},
		"":              {},
		"v1.x.3":        {},
		"v70000.1.1":    {},
	}
	for in, want := range cases {
		if got := numericVersion(in); got != want {
			t.Errorf("numericVersion(%q) = %v, want %v", in, got, want)
		}
	}
}

// block 是解析出的版本资源节点。
type block struct {
	key      string
	valueLen uint16
	text     bool
	value    []byte
	children []block
}

func align4(n int) int { return (n + 3) &^ 3 }

func decodeUTF16Z(b []byte) (string, int) {
	var u []uint16
	for i := 0; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			return string(utf16.Decode(u)), i + 2
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u)), len(b)
}

// parseBlock 按 VS_VERSIONINFO 的通用节点格式解析。
func parseBlock(t *testing.T, b []byte) block {
	t.Helper()
	if len(b) < 6 {
		t.Fatalf("block too short: %d", len(b))
	}
	length := int(binary.LittleEndian.Uint16(b))
	if length > len(b) {
		t.Fatalf("wLength %d exceeds remaining %d", length, len(b))
	}
	b = b[:length]
	n := block{valueLen: binary.LittleEndian.Uint16(b[2:]), text: binary.LittleEndian.Uint16(b[4:]) == 1}
	key, used := decodeUTF16Z(b[6:])
	n.key = key
	off := align4(6 + used)
	size := int(n.valueLen)
	if n.text {
		size *= 2
	}
	if size > 0 {
		n.value = b[off : off+size]
		off += size
	}
	for off = align4(off); off < len(b); off = align4(off) {
		c := parseBlock(t, b[off:])
		n.children = append(n.children, c)
		off += int(binary.LittleEndian.Uint16(b[off:]))
	}
	return n
}

func TestVersionInfoLayout(t *testing.T) {
	b := versionInfo("v1.2.3-rc.1")
	if got := int(binary.LittleEndian.Uint16(b)); got != len(b) {
		t.Fatalf("wLength = %d, len = %d", got, len(b))
	}
	root := parseBlock(t, b)
	if root.key != "VS_VERSION_INFO" || root.valueLen != 52 || root.text {
		t.Fatalf("root = %q valueLen=%d text=%v", root.key, root.valueLen, root.text)
	}
	fixed := root.value
	u32 := func(off int) uint32 { return binary.LittleEndian.Uint32(fixed[off:]) }
	if u32(0) != 0xFEEF04BD {
		t.Fatalf("signature = %#x", u32(0))
	}
	if u32(8) != 1<<16|2 || u32(12) != 3<<16 {
		t.Fatalf("file version = %#x %#x", u32(8), u32(12))
	}
	if u32(16) != u32(8) || u32(20) != u32(12) {
		t.Fatal("product version should equal file version")
	}
	if u32(28)&0x2 == 0 {
		t.Fatal("pre-release versions should set VS_FF_PRERELEASE")
	}
	if u32(32) != 0x40004 || u32(36) != 1 {
		t.Fatalf("file OS/type = %#x %#x", u32(32), u32(36))
	}

	if len(root.children) != 2 || root.children[0].key != "StringFileInfo" || root.children[1].key != "VarFileInfo" {
		t.Fatalf("root children = %+v", root.children)
	}
	tables := root.children[0].children
	if len(tables) != 1 || tables[0].key != "080404b0" {
		t.Fatalf("string tables = %+v", tables)
	}
	strs := map[string]string{}
	for _, s := range tables[0].children {
		if !s.text {
			t.Fatalf("string %q should be text", s.key)
		}
		v, _ := decodeUTF16Z(s.value)
		if int(s.valueLen) != len(utf16.Encode([]rune(v)))+1 {
			t.Fatalf("string %q valueLen = %d for %q", s.key, s.valueLen, v)
		}
		strs[s.key] = v
	}
	want := map[string]string{
		"CompanyName":      "MinIO Yu",
		"FileDescription":  "MinIO Yu 文件存储",
		"FileVersion":      "v1.2.3-rc.1",
		"InternalName":     "minio-yu",
		"LegalCopyright":   "GNU AGPLv3",
		"OriginalFilename": "minio-yu.exe",
		"ProductName":      "MinIO Yu",
		"ProductVersion":   "v1.2.3-rc.1",
	}
	for k, v := range want {
		if strs[k] != v {
			t.Errorf("%s = %q, want %q", k, strs[k], v)
		}
	}

	vars := root.children[1].children
	if len(vars) != 1 || vars[0].key != "Translation" || len(vars[0].value) != 4 {
		t.Fatalf("var file info = %+v", vars)
	}
	if lang, cp := binary.LittleEndian.Uint16(vars[0].value), binary.LittleEndian.Uint16(vars[0].value[2:]); lang != 0x0804 || cp != 1200 {
		t.Fatalf("translation = %#x %d", lang, cp)
	}
}

func TestVersionInfoReleaseFlags(t *testing.T) {
	root := parseBlock(t, versionInfo("v1.2.3"))
	if flags := binary.LittleEndian.Uint32(root.value[28:]); flags != 0 {
		t.Fatalf("release flags = %#x", flags)
	}
}

func TestManifestVersion(t *testing.T) {
	for in, want := range map[string]string{"v1.2.3": `version="1.2.3.0"`, "dev-abc": `version="0.0.0.0"`} {
		if m := string(manifest(in)); !strings.Contains(m, want) || !strings.Contains(m, `level="asInvoker"`) {
			t.Errorf("manifest(%q) missing %s or asInvoker", in, want)
		}
	}
}

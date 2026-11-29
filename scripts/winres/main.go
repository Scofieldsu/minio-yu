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

// Command winres 生成 minio-yu.exe 的 Windows 资源（图标、清单、版本信息），
// 构建脚本在 go build 之前调用，产物放在仓库根目录随 main 包一起链接：
//
//	go run ./scripts/winres -version v1.2.3 -out rsrc_windows_amd64.syso
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"

	"github.com/akavel/rsrc/binutil"
	"github.com/akavel/rsrc/coff"
	"github.com/akavel/rsrc/ico"
)

const rtVersion = 16

// iconGroup 对应 GRPICONDIR：图标组引用各个 RT_ICON 的资源 ID。
type iconGroup struct {
	ico.ICONDIR
	Entries []iconGroupEntry
}

type iconGroupEntry struct {
	ico.IconDirEntryCommon
	ID uint16
}

func (g iconGroup) Size() int64 {
	return int64(binary.Size(g.ICONDIR) + len(g.Entries)*binary.Size(iconGroupEntry{}))
}

func main() {
	version := flag.String("version", "dev", "版本号，写入文件属性")
	out := flag.String("out", "rsrc_windows_amd64.syso", "输出文件")
	arch := flag.String("arch", "amd64", "目标架构")
	icon := flag.String("icon", "internal/yulauncher/tray/icon.ico", "图标文件")
	flag.Parse()
	if err := build(*out, *arch, *icon, *version); err != nil {
		fmt.Fprintln(os.Stderr, "winres:", err)
		os.Exit(1)
	}
}

func build(out, arch, iconPath, version string) error {
	c := coff.NewRSRC()
	if err := c.Arch(arch); err != nil {
		return err
	}
	f, err := os.Open(iconPath)
	if err != nil {
		return err
	}
	defer f.Close()
	icons, err := ico.DecodeHeaders(f)
	if err != nil {
		return fmt.Errorf("%s: %w", iconPath, err)
	}
	if len(icons) == 0 {
		return fmt.Errorf("%s: 没有图标", iconPath)
	}
	group := iconGroup{ICONDIR: ico.ICONDIR{Type: 1, Count: uint16(len(icons))}}
	for i, icon := range icons {
		id := uint16(i + 1)
		c.AddResource(coff.RT_ICON, id, io.NewSectionReader(f, int64(icon.ImageOffset), int64(icon.BytesInRes)))
		group.Entries = append(group.Entries, iconGroupEntry{icon.IconDirEntryCommon, id})
	}
	c.AddResource(coff.RT_GROUP_ICON, 1, group)
	c.AddResource(coff.RT_MANIFEST, 1, bytes.NewReader(manifest(version)))
	c.AddResource(rtVersion, 1, bytes.NewReader(versionInfo(version)))
	c.Freeze()
	return writeCoff(c, out)
}

// writeCoff 按 rsrc 的写法输出：普通字段按小端写，资源数据整体拷贝。
func writeCoff(c *coff.Coff, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := binutil.Writer{W: f}
	binutil.Walk(c, func(v reflect.Value, _ string) error {
		if binutil.Plain(v.Kind()) {
			w.WriteLE(v.Interface())
			return nil
		}
		if r, ok := v.Interface().(binutil.SizedReader); ok {
			w.WriteFromSized(r)
			return binutil.WALK_SKIP
		}
		return nil
	})
	if err := f.Close(); w.Err == nil {
		w.Err = err
	}
	return w.Err
}

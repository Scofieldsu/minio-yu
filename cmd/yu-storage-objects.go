// Copyright (c) 2015-2021 MinIO, Inc.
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

package cmd

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	yuTextPreviewLimit = 1 << 20
	yuSearchLimit      = 500
)

var yuCompoundExts = []string{".tar.gz", ".tar.bz2", ".tar.xz"}

// ==================== 路径 ====================

func yuBaseName(key string) string {
	key = strings.TrimSuffix(key, "/")
	return key[strings.LastIndex(key, "/")+1:]
}

func yuParentPrefix(key string) string {
	key = strings.TrimSuffix(key, "/")
	return key[:strings.LastIndex(key, "/")+1]
}

// yuCheckObjectPath 校验对象 key：不以 / 开头，没有空段、. 和 ..；folder 为 true 时允许以 / 结尾
func yuCheckObjectPath(key string, folder bool) error {
	if key == "" || len(key) > 1024 {
		return yuErrf(http.StatusBadRequest, "路径不能为空，也不能超过 1024 个字符")
	}
	body := key
	if strings.HasSuffix(key, "/") {
		if !folder {
			return yuErrf(http.StatusBadRequest, "文件路径不能以 / 结尾")
		}
		body = strings.TrimSuffix(key, "/")
	}
	for _, seg := range strings.Split(body, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return yuErrf(http.StatusBadRequest, "路径「%s」不合法", key)
		}
	}
	return nil
}

func yuCheckPrefix(prefix string) error {
	if prefix == "" {
		return nil
	}
	if !strings.HasSuffix(prefix, "/") {
		return yuErrf(http.StatusBadRequest, "目录前缀必须以 / 结尾")
	}
	return yuCheckObjectPath(prefix, true)
}

func yuCheckName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", yuErrf(http.StatusBadRequest, "名称不能为空，不能包含 / 或 \\")
	}
	return name, nil
}

func yuRenameTarget(key, newName string) (string, error) {
	name, err := yuCheckName(newName)
	if err != nil {
		return "", err
	}
	if strings.HasSuffix(key, "/") {
		name += "/"
	}
	return yuParentPrefix(key) + name, nil
}

// ==================== 重名 ====================

func yuSplitExt(name string) (stem, ext string) {
	lower := strings.ToLower(name)
	for _, e := range yuCompoundExts {
		if strings.HasSuffix(lower, e) && len(name) > len(e) {
			return name[:len(name)-len(e)], name[len(name)-len(e):]
		}
	}
	if dot := strings.LastIndex(name, "."); dot > 0 {
		return name[:dot], name[dot:]
	}
	return name, ""
}

// yuUniqueKey 在 key 的同级目录生成不在 taken 里的名字："a (1).txt"、"dir (1)/"
func yuUniqueKey(key string, taken map[string]bool) string {
	folder := strings.HasSuffix(key, "/")
	stem, ext := yuBaseName(key), ""
	if !folder {
		stem, ext = yuSplitExt(stem)
	}
	suffix := ""
	if folder {
		suffix = "/"
	}
	parent := yuParentPrefix(key)
	for n := 1; ; n++ {
		candidate := fmt.Sprintf("%s%s (%d)%s%s", parent, stem, n, ext, suffix)
		if !taken[candidate] {
			return candidate
		}
	}
}

// yuNamesUnder 列出 parent 下一层的文件与子目录（子目录以 / 结尾）
func yuNamesUnder(ctx context.Context, s yuS3, bucket, parent string) (map[string]bool, error) {
	names := map[string]bool{}
	err := s.Walk(ctx, bucket, parent, false, func(o yuObj) bool {
		names[o.Key] = true
		return true
	})
	return names, err
}

// yuExistsWithSuggestions keys 中已存在的项（文件按 key，文件夹按前缀），以及每个冲突项的不重名建议；
// 建议名同时避开已有对象和同一批里的其他 key
func yuExistsWithSuggestions(ctx context.Context, s yuS3, bucket string, keys []string) ([]string, map[string]string, error) {
	existing := []string{}
	suggestions := map[string]string{}
	listed := map[string]map[string]bool{}
	reserved := map[string]bool{}
	for _, k := range keys {
		reserved[k] = true
	}
	seen := map[string]bool{}
	for _, k := range keys {
		if seen[k] {
			continue
		}
		seen[k] = true
		parent := yuParentPrefix(k)
		names, ok := listed[parent]
		if !ok {
			var err error
			if names, err = yuNamesUnder(ctx, s, bucket, parent); err != nil {
				return nil, nil, err
			}
			listed[parent] = names
			for n := range names {
				reserved[n] = true
			}
		}
		if names[k] {
			existing = append(existing, k)
			sug := yuUniqueKey(k, reserved)
			reserved[sug] = true
			suggestions[k] = sug
		}
	}
	return existing, suggestions, nil
}

// ==================== 列表 ====================

type yuFileInfo struct {
	Name         string     `json:"name"`
	Size         int64      `json:"size"`
	LastModified *time.Time `json:"lastModified"`
}

func yuTimePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// yuListDir 文件夹视图：prefix 下一层的文件和子目录（跳过 prefix 自身的占位符）
func yuListDir(ctx context.Context, s yuS3, bucket, prefix string) ([]yuFileInfo, []string, error) {
	files := []yuFileInfo{}
	folders := []string{}
	err := s.Walk(ctx, bucket, prefix, false, func(o yuObj) bool {
		switch {
		case o.Key == prefix:
		case o.IsDir:
			folders = append(folders, o.Key)
		default:
			files = append(files, yuFileInfo{Name: o.Key, Size: o.Size, LastModified: yuTimePtr(o.LastModified)})
		}
		return true
	})
	sort.Strings(folders)
	return files, folders, err
}

// ==================== 移动 / 复制 ====================

type yuMoveItem struct {
	Src       string `json:"src"`
	Dst       string `json:"dst"`
	Overwrite bool   `json:"overwrite"`
}

func yuKeyExists(ctx context.Context, s yuS3, bucket, key string, cache map[string]map[string]bool) (bool, error) {
	parent := yuParentPrefix(key)
	names, ok := cache[parent]
	if !ok {
		var err error
		if names, err = yuNamesUnder(ctx, s, bucket, parent); err != nil {
			return false, err
		}
		cache[parent] = names
	}
	return names[key], nil
}

// yuPlanMove 校验移动请求并展开文件夹，返回 [源 key, 目标 key]；目标已存在且未声明覆盖时 409（附 conflicts）
func yuPlanMove(ctx context.Context, s yuS3, srcBucket string, items []yuMoveItem, dstBucket string) ([][2]string, error) {
	if len(items) == 0 {
		return nil, yuErrf(http.StatusBadRequest, "缺少参数 items")
	}
	plan := [][2]string{}
	conflicts := []string{}
	cache := map[string]map[string]bool{}
	for _, it := range items {
		if err := yuCheckObjectPath(it.Src, true); err != nil {
			return nil, err
		}
		if err := yuCheckObjectPath(it.Dst, true); err != nil {
			return nil, err
		}
		srcFolder := strings.HasSuffix(it.Src, "/")
		if srcFolder != strings.HasSuffix(it.Dst, "/") {
			return nil, yuErrf(http.StatusBadRequest, "文件夹只能移动成文件夹，文件只能移动成文件")
		}
		if srcBucket == dstBucket && it.Src == it.Dst {
			continue
		}
		if srcFolder && srcBucket == dstBucket && strings.HasPrefix(it.Dst, it.Src) {
			return nil, yuErrf(http.StatusBadRequest, "不能把文件夹「%s」移动到它自己里面", yuBaseName(it.Src))
		}
		if !it.Overwrite {
			exists, err := yuKeyExists(ctx, s, dstBucket, it.Dst, cache)
			if err != nil {
				return nil, err
			}
			if exists {
				conflicts = append(conflicts, it.Dst)
				continue
			}
		}
		if srcFolder {
			objs, err := yuList(ctx, s, srcBucket, it.Src, true)
			if err != nil {
				return nil, err
			}
			if len(objs) == 0 {
				return nil, yuErrf(http.StatusNotFound, "文件夹「%s」不存在", yuBaseName(it.Src))
			}
			for _, o := range objs {
				plan = append(plan, [2]string{o.Key, it.Dst + o.Key[len(it.Src):]})
			}
			continue
		}
		if _, err := s.Stat(ctx, srcBucket, it.Src); err != nil {
			if yuIsNotFound(err) {
				return nil, yuErrf(http.StatusNotFound, "文件「%s」不存在", yuBaseName(it.Src))
			}
			return nil, err
		}
		plan = append(plan, [2]string{it.Src, it.Dst})
	}
	if len(conflicts) > 0 {
		names := make([]string, 0, 5)
		for i, c := range conflicts {
			if i == 5 {
				break
			}
			names = append(names, yuBaseName(c))
		}
		return nil, &yuStorageErr{
			Status: http.StatusConflict,
			Msg:    "目标位置已存在同名项：" + strings.Join(names, "、"),
			Extra:  map[string]any{"conflicts": conflicts},
		}
	}
	return plan, nil
}

// yuExecMove 先全部复制再删源，中途失败时源文件都还在
func yuExecMove(ctx context.Context, s yuS3, srcBucket, dstBucket string, plan [][2]string, copyOnly bool, p yuProgress) (int, error) {
	p.SetTotal(len(plan))
	for _, kv := range plan {
		if err := s.Copy(ctx, srcBucket, kv[0], dstBucket, kv[1]); err != nil {
			return 0, err
		}
		p.Step()
	}
	if copyOnly {
		return len(plan), nil
	}
	srcs := make([]string, 0, len(plan))
	for _, kv := range plan {
		srcs = append(srcs, kv[0])
	}
	if failed, err := s.Remove(ctx, srcBucket, srcs); len(failed) > 0 {
		if yuIsDenied(err) {
			return len(plan), yuErrf(http.StatusForbidden, "已复制到目标位置，但没有删除 %d 个源文件的权限", len(failed))
		}
		return len(plan), fmt.Errorf("已复制到目标位置，但有 %d 个源文件删除失败：%w", len(failed), err)
	}
	return len(plan), nil
}

// ==================== 文本预览 ====================

// yuDecodeText 文本预览解码：带 BOM 或合法的 UTF-8 直接用（容忍截断处切开的半个字符），否则按 GB18030（Windows 日志常见）
func yuDecodeText(data []byte, truncated bool) (text, encoding string, binary bool) {
	head := data
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return "", "", true
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(data) {
		return string(data), "utf-8", false
	}
	if truncated {
		for cut := 1; cut <= 3 && cut < len(data); cut++ {
			if utf8.Valid(data[:len(data)-cut]) {
				return string(data[:len(data)-cut]), "utf-8", false
			}
		}
	}
	if decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(data); err == nil {
		bad := strings.Count(string(decoded), string(utf8.RuneError))
		if bad <= 1 || bad*100 < utf8.RuneCount(decoded) {
			return string(decoded), "gb18030", false
		}
	}
	return strings.ToValidUTF8(string(data), string(utf8.RuneError)), "utf-8", false
}

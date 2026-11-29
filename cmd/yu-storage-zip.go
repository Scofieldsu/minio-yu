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
	"archive/zip"
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// 打包占一个连接直到下载结束，所以限制总大小和文件数，超出建议改用分享链接
var (
	yuZipMaxBytes int64 = 2 << 30
	yuZipMaxFiles       = 5000
)

const yuZipTokenTTL = 60 * time.Second

type yuZipEntry struct {
	Key      string
	Name     string
	Size     int64
	Modified time.Time
}

// yuZipPlan 展开选中的文件和文件夹；zip 内路径相对 prefix（当前目录）
func yuZipPlan(ctx context.Context, s yuS3, bucket string, paths []string, prefix string) ([]yuZipEntry, error) {
	if err := yuCheckPrefix(prefix); err != nil {
		return nil, err
	}
	var entries []yuZipEntry
	var total int64
	seen := map[string]bool{}
	add := func(key string, size int64, mod time.Time) {
		if seen[key] {
			return
		}
		seen[key] = true
		name := key
		if prefix != "" && strings.HasPrefix(key, prefix) {
			name = key[len(prefix):]
		}
		entries = append(entries, yuZipEntry{Key: key, Name: name, Size: size, Modified: mod})
		total += size
	}
	for _, p := range paths {
		if err := yuCheckObjectPath(p, true); err != nil {
			return nil, err
		}
		if strings.HasSuffix(p, "/") {
			err := s.Walk(ctx, bucket, p, true, func(o yuObj) bool {
				if !o.IsDir {
					add(o.Key, o.Size, o.LastModified)
				}
				return len(entries) <= yuZipMaxFiles
			})
			if err != nil {
				return nil, err
			}
			continue
		}
		st, err := s.Stat(ctx, bucket, p)
		if err != nil {
			if yuIsNotFound(err) {
				return nil, yuErrf(http.StatusNotFound, "文件「%s」不存在", yuBaseName(p))
			}
			return nil, err
		}
		add(p, st.Size, st.LastModified)
	}
	if len(entries) > yuZipMaxFiles || total > yuZipMaxBytes {
		return nil, yuErrf(http.StatusRequestEntityTooLarge,
			"选中内容超过打包上限（%d 个文件 / %d GB），请改用分享链接", yuZipMaxFiles, yuZipMaxBytes>>30)
	}
	if len(entries) == 0 {
		return nil, yuErrf(http.StatusBadRequest, "选中的文件夹是空的")
	}
	return entries, nil
}

func yuZipName(bucket string, paths []string, now time.Time) string {
	if len(paths) == 1 {
		return yuBaseName(paths[0]) + ".zip"
	}
	return bucket + "_" + now.Format("20060102_150405") + ".zip"
}

// yuZipWrite 边读边写 zip（不压缩，安装包等本身多已压缩）；打包过程中被删掉的文件跳过
func yuZipWrite(ctx context.Context, w io.Writer, get func(key string) (io.ReadCloser, error), entries []yuZipEntry) error {
	zw := zip.NewWriter(w)
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		rc, err := get(e.Key)
		if err != nil {
			if yuIsNotFound(err) {
				continue
			}
			return err
		}
		mod := e.Modified
		if mod.IsZero() {
			mod = time.Now()
		}
		fw, err := zw.CreateHeader(&zip.FileHeader{Name: e.Name, Method: zip.Store, Modified: mod})
		if err == nil {
			_, err = io.Copy(fw, rc)
		}
		rc.Close()
		if err != nil {
			return err
		}
	}
	return zw.Close()
}

type yuZipTicket struct {
	User     string
	Bucket   string
	Filename string
	Entries  []yuZipEntry
	Expires  time.Time
}

// yuZipTokens 一次性下载令牌：校验通过的打包范围先记下来，浏览器再用 GET 直接下载
type yuZipTokens struct {
	mu  sync.Mutex
	m   map[string]yuZipTicket
	now func() time.Time
}

func newYuZipTokens() *yuZipTokens {
	return &yuZipTokens{m: map[string]yuZipTicket{}, now: time.Now}
}

func (z *yuZipTokens) Create(user, bucket string, entries []yuZipEntry, filename string) string {
	now := z.now()
	token := yuRandHex(16)
	z.mu.Lock()
	defer z.mu.Unlock()
	for k, v := range z.m {
		if now.After(v.Expires) {
			delete(z.m, k)
		}
	}
	z.m[token] = yuZipTicket{User: user, Bucket: bucket, Filename: filename, Entries: entries, Expires: now.Add(yuZipTokenTTL)}
	return token
}

func (z *yuZipTokens) Take(token, user string) (yuZipTicket, bool) {
	z.mu.Lock()
	defer z.mu.Unlock()
	t, ok := z.m[token]
	delete(z.m, token)
	if !ok || t.User != user || z.now().After(t.Expires) {
		return yuZipTicket{}, false
	}
	return t, true
}

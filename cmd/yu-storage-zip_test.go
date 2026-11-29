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
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

func TestYuZipPlan(t *testing.T) {
	ctx := context.Background()
	w := newYuFakeWorld()
	w.put("docs", "cur/a.txt", "cur/dir/", "cur/dir/b.txt", "cur/dir/sub/c.txt", "cur/empty/", "other.txt")
	s := w.root()

	entries, err := yuZipPlan(ctx, s, "docs", []string{"cur/a.txt", "cur/dir/", "cur/a.txt"}, "cur/")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Key+"=>"+e.Name)
	}
	want := "cur/a.txt=>a.txt,cur/dir/b.txt=>dir/b.txt,cur/dir/sub/c.txt=>dir/sub/c.txt"
	if strings.Join(names, ",") != want {
		t.Fatalf("entries = %v", names)
	}
	// 不在当前目录下的 key 保留完整路径
	entries, _ = yuZipPlan(ctx, s, "docs", []string{"other.txt"}, "cur/")
	if entries[0].Name != "other.txt" {
		t.Fatalf("name = %q", entries[0].Name)
	}
	if _, err = yuZipPlan(ctx, s, "docs", []string{"cur/empty/"}, "cur/"); yuStatusOf(err) != 400 {
		t.Fatalf("empty folder should be 400: %v", err)
	}
	if _, err = yuZipPlan(ctx, s, "docs", []string{"nope.txt"}, ""); yuStatusOf(err) != 404 {
		t.Fatalf("missing file should be 404: %v", err)
	}

	old := yuZipMaxFiles
	yuZipMaxFiles = 2
	defer func() { yuZipMaxFiles = old }()
	if _, err = yuZipPlan(ctx, s, "docs", []string{"cur/dir/", "cur/a.txt"}, "cur/"); yuStatusOf(err) != 413 {
		t.Fatalf("too many files should be 413: %v", err)
	}
}

func TestYuZipName(t *testing.T) {
	now := time.Date(2026, 11, 29, 9, 8, 7, 0, time.Local)
	if got := yuZipName("docs", []string{"reports/"}, now); got != "reports.zip" {
		t.Errorf("single folder: %q", got)
	}
	if got := yuZipName("docs", []string{"a.txt", "b.txt"}, now); got != "docs_20261129_090807.zip" {
		t.Errorf("multiple: %q", got)
	}
}

func TestYuZipWriteRoundTrip(t *testing.T) {
	content := map[string]string{"a.txt": "hello", "dir/中文.txt": "世界"}
	entries := []yuZipEntry{
		{Key: "a.txt", Name: "a.txt", Size: 5},
		{Key: "gone.txt", Name: "gone.txt", Size: 1},
		{Key: "dir/中文.txt", Name: "dir/中文.txt", Size: int64(len("世界"))},
	}
	get := func(key string) (io.ReadCloser, error) {
		data, ok := content[key]
		if !ok {
			return nil, yuFakeNoKey
		}
		return io.NopCloser(strings.NewReader(data)), nil
	}
	var buf bytes.Buffer
	if err := yuZipWrite(context.Background(), &buf, get, entries); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 2 {
		t.Fatalf("deleted file should be skipped, got %d files", len(zr.File))
	}
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		if string(data) != content[f.Name] || f.Method != zip.Store {
			t.Errorf("%s: %q method=%d", f.Name, data, f.Method)
		}
	}
}

func TestYuZipTokens(t *testing.T) {
	now := time.Now()
	z := newYuZipTokens()
	z.now = func() time.Time { return now }
	tok := z.Create("alice", "docs", []yuZipEntry{{Key: "a"}}, "a.zip")
	if _, ok := z.Take(tok, "bob"); ok {
		t.Fatal("another user must not use the token")
	}
	tok = z.Create("alice", "docs", nil, "a.zip")
	if tk, ok := z.Take(tok, "alice"); !ok || tk.Bucket != "docs" || tk.Filename != "a.zip" {
		t.Fatalf("take: %+v %v", tk, ok)
	}
	if _, ok := z.Take(tok, "alice"); ok {
		t.Fatal("token is one-time")
	}
	tok = z.Create("alice", "docs", nil, "a.zip")
	now = now.Add(61 * time.Second)
	if _, ok := z.Take(tok, "alice"); ok {
		t.Fatal("token expires after 60 seconds")
	}
}

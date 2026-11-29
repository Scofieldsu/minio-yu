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
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

type yuNopProgress struct{ total, done int }

func (p *yuNopProgress) SetTotal(n int) { p.total = n }
func (p *yuNopProgress) Step()          { p.done++ }

func yuStatusOf(err error) int {
	var se *yuStorageErr
	if errors.As(err, &se) {
		return se.Status
	}
	return 0
}

func TestYuSplitExt(t *testing.T) {
	cases := map[string][2]string{
		"report.pdf":      {"report", ".pdf"},
		"backup.tar.gz":   {"backup", ".tar.gz"},
		"logs.TAR.XZ":     {"logs", ".TAR.XZ"},
		"README":          {"README", ""},
		".env":            {".env", ""},
		"archive.tar.gz2": {"archive.tar", ".gz2"},
	}
	for in, want := range cases {
		stem, ext := yuSplitExt(in)
		if stem != want[0] || ext != want[1] {
			t.Errorf("yuSplitExt(%q) = %q, %q; want %q, %q", in, stem, ext, want[0], want[1])
		}
	}
}

func TestYuUniqueKey(t *testing.T) {
	taken := map[string]bool{"a/r.pdf": true, "a/r (1).pdf": true, "a/d/": true, "x.tar.gz": true}
	if got := yuUniqueKey("a/r.pdf", taken); got != "a/r (2).pdf" {
		t.Errorf("file: got %q", got)
	}
	if got := yuUniqueKey("a/d/", taken); got != "a/d (1)/" {
		t.Errorf("folder: got %q", got)
	}
	if got := yuUniqueKey("x.tar.gz", taken); got != "x (1).tar.gz" {
		t.Errorf("compound ext: got %q", got)
	}
}

func TestYuExistsWithSuggestions(t *testing.T) {
	w := newYuFakeWorld()
	w.put("docs", "r.pdf", "r (1).pdf", "imgs/a.png", "empty/")
	existing, sugg, err := yuExistsWithSuggestions(context.Background(), w.root(), "docs",
		[]string{"r.pdf", "imgs/", "empty/", "new.txt", "imgs/a.png", "imgs/b.png"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(existing, []string{"r.pdf", "imgs/", "empty/", "imgs/a.png"}) {
		t.Fatalf("existing = %v", existing)
	}
	want := map[string]string{"r.pdf": "r (2).pdf", "imgs/": "imgs (1)/", "empty/": "empty (1)/", "imgs/a.png": "imgs/a (1).png"}
	if !reflect.DeepEqual(sugg, want) {
		t.Fatalf("suggestions = %v", sugg)
	}

	// 建议名要避开同一批里的其他 key（否则换名后会和它撞上）
	existing, sugg, _ = yuExistsWithSuggestions(context.Background(), w.root(), "docs", []string{"r.pdf", "r (2).pdf"})
	if len(existing) != 1 || sugg["r.pdf"] != "r (3).pdf" {
		t.Fatalf("unexpected: %v %v", existing, sugg)
	}
}

func TestYuCheckObjectPath(t *testing.T) {
	good := []string{"a.txt", "dir/a.txt", "中文/文件 1.txt", "a..b"}
	bad := []string{"", "/a", "a/", "a//b", "a/../b", "./a", "..", "a/."}
	for _, p := range good {
		if err := yuCheckObjectPath(p, false); err != nil {
			t.Errorf("%q should be valid: %v", p, err)
		}
	}
	for _, p := range bad {
		if err := yuCheckObjectPath(p, false); err == nil {
			t.Errorf("%q should be rejected", p)
		}
	}
	if err := yuCheckObjectPath("dir/sub/", true); err != nil {
		t.Errorf("folder path should be valid: %v", err)
	}
	if err := yuCheckPrefix(""); err != nil {
		t.Errorf("empty prefix should be valid: %v", err)
	}
	if err := yuCheckPrefix("dir"); err == nil {
		t.Error("prefix without trailing slash should be rejected")
	}
}

func TestYuCheckName(t *testing.T) {
	for _, n := range []string{"a", "报告.pdf", "a b"} {
		if _, err := yuCheckName(n); err != nil {
			t.Errorf("%q should be valid: %v", n, err)
		}
	}
	for _, n := range []string{"", "  ", "a/b", `a\b`, ".", ".."} {
		if _, err := yuCheckName(n); err == nil {
			t.Errorf("%q should be rejected", n)
		}
	}
	if got, _ := yuRenameTarget("dir/old.txt", " new.txt "); got != "dir/new.txt" {
		t.Errorf("rename file: %q", got)
	}
	if got, _ := yuRenameTarget("dir/sub/", "x"); got != "dir/x/" {
		t.Errorf("rename folder: %q", got)
	}
}

func TestYuListDir(t *testing.T) {
	w := newYuFakeWorld()
	w.put("docs", "a.txt", "reports/", "reports/q1.pdf", "reports/2026/q4.pdf", "img/x.png")
	files, folders, err := yuListDir(context.Background(), w.root(), "docs", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "a.txt" || !reflect.DeepEqual(folders, []string{"img/", "reports/"}) {
		t.Fatalf("root: files=%+v folders=%v", files, folders)
	}
	files, folders, _ = yuListDir(context.Background(), w.root(), "docs", "reports/")
	if len(files) != 1 || files[0].Name != "reports/q1.pdf" || !reflect.DeepEqual(folders, []string{"reports/2026/"}) {
		t.Fatalf("reports/: files=%+v folders=%v (own marker must be skipped)", files, folders)
	}
}

func TestYuPlanMove(t *testing.T) {
	ctx := context.Background()
	w := newYuFakeWorld()
	w.put("docs", "a.txt", "b.txt", "dir/", "dir/x.txt", "dir/sub/y.txt", "dst/", "dst/a.txt")
	w.put("media")
	s := w.root()

	plan, err := yuPlanMove(ctx, s, "docs", []yuMoveItem{{Src: "dir/", Dst: "dst/dir/"}, {Src: "b.txt", Dst: "dst/b.txt"}}, "docs")
	if err != nil {
		t.Fatal(err)
	}
	want := [][2]string{{"dir/", "dst/dir/"}, {"dir/sub/y.txt", "dst/dir/sub/y.txt"}, {"dir/x.txt", "dst/dir/x.txt"}, {"b.txt", "dst/b.txt"}}
	if !reflect.DeepEqual(plan, want) {
		t.Fatalf("plan = %v", plan)
	}

	_, err = yuPlanMove(ctx, s, "docs", []yuMoveItem{{Src: "a.txt", Dst: "dst/a.txt"}, {Src: "b.txt", Dst: "dst/b.txt"}}, "docs")
	var se *yuStorageErr
	if !errors.As(err, &se) || se.Status != 409 || !reflect.DeepEqual(se.Extra["conflicts"], []string{"dst/a.txt"}) {
		t.Fatalf("expected 409 with conflicts, got %v", err)
	}

	if _, err = yuPlanMove(ctx, s, "docs", []yuMoveItem{{Src: "a.txt", Dst: "dst/a.txt", Overwrite: true}}, "docs"); err != nil {
		t.Fatalf("overwrite should pass: %v", err)
	}
	if _, err = yuPlanMove(ctx, s, "docs", []yuMoveItem{{Src: "dir/", Dst: "dir/sub/dir/"}}, "docs"); yuStatusOf(err) != 400 {
		t.Fatalf("moving a folder into itself should be 400, got %v", err)
	}
	if _, err = yuPlanMove(ctx, s, "docs", []yuMoveItem{{Src: "dir/", Dst: "dir/sub/dir/"}}, "media"); err != nil {
		t.Fatalf("same path in another bucket is fine: %v", err)
	}
	if _, err = yuPlanMove(ctx, s, "docs", []yuMoveItem{{Src: "a.txt", Dst: "x/"}}, "docs"); yuStatusOf(err) != 400 {
		t.Fatalf("file to folder should be 400, got %v", err)
	}
	if _, err = yuPlanMove(ctx, s, "docs", []yuMoveItem{{Src: "missing.txt", Dst: "m.txt"}}, "docs"); yuStatusOf(err) != 404 {
		t.Fatalf("missing source should be 404, got %v", err)
	}
	if plan, err = yuPlanMove(ctx, s, "docs", []yuMoveItem{{Src: "a.txt", Dst: "a.txt"}}, "docs"); err != nil || len(plan) != 0 {
		t.Fatalf("same location should be a no-op: %v %v", plan, err)
	}
}

func TestYuExecMove(t *testing.T) {
	ctx := context.Background()
	w := newYuFakeWorld()
	w.put("docs", "dir/", "dir/x.txt", "keep.txt")
	w.put("media")
	plan := [][2]string{{"dir/", "dir/"}, {"dir/x.txt", "dir/x.txt"}}

	p := &yuNopProgress{}
	n, err := yuExecMove(ctx, w.root(), "docs", "media", plan, true, p)
	if err != nil || n != 2 || p.total != 2 || p.done != 2 {
		t.Fatalf("copy: n=%d err=%v progress=%+v", n, err, p)
	}
	if !reflect.DeepEqual(w.keys("docs"), []string{"dir/", "dir/x.txt", "keep.txt"}) {
		t.Fatalf("copy must keep sources: %v", w.keys("docs"))
	}

	w.put("other")
	if _, err = yuExecMove(ctx, w.root(), "docs", "other", plan, false, &yuNopProgress{}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w.keys("docs"), []string{"keep.txt"}) || !reflect.DeepEqual(w.keys("other"), []string{"dir/", "dir/x.txt"}) {
		t.Fatalf("move: docs=%v other=%v", w.keys("docs"), w.keys("other"))
	}

	// 没有删除权限时目标已复制、源保留，返回 403
	w.put("docs", "locked.txt")
	_, err = yuExecMove(ctx, w.as("delete:docs/locked"), "docs", "media", [][2]string{{"locked.txt", "locked.txt"}}, false, &yuNopProgress{})
	if yuStatusOf(err) != 403 {
		t.Fatalf("expected 403, got %v", err)
	}
	if !strings.Contains(strings.Join(w.keys("docs"), ","), "locked.txt") {
		t.Fatal("source must remain when delete is denied")
	}
}

func TestYuDecodeText(t *testing.T) {
	text, enc, bin := yuDecodeText([]byte("hello 世界"), false)
	if bin || enc != "utf-8" || text != "hello 世界" {
		t.Errorf("utf-8: %q %q %v", text, enc, bin)
	}
	text, enc, _ = yuDecodeText(append([]byte{0xEF, 0xBB, 0xBF}, []byte("bom")...), false)
	if text != "bom" || enc != "utf-8" {
		t.Errorf("bom: %q %q", text, enc)
	}
	full := []byte("日志")
	text, enc, _ = yuDecodeText(full[:len(full)-1], true)
	if text != "日" || enc != "utf-8" {
		t.Errorf("truncated utf-8: %q %q", text, enc)
	}
	gb, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("任务失败：找不到窗口"))
	text, enc, _ = yuDecodeText(gb, false)
	if text != "任务失败：找不到窗口" || enc != "gb18030" {
		t.Errorf("gb18030: %q %q", text, enc)
	}
	if _, _, bin = yuDecodeText([]byte{'M', 'Z', 0, 0, 1}, false); !bin {
		t.Error("NUL bytes should be detected as binary")
	}
}

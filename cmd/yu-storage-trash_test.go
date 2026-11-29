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
	"time"
)

func newTestYuTrash(w *yuFakeWorld, now *time.Time) *yuTrash {
	t := newYuTrash(newYuMemMeta(), w.root())
	t.now = func() time.Time { return *now }
	t.retention = func() time.Duration { return 7 * 24 * time.Hour }
	return t
}

func yuTrashKeys(w *yuFakeWorld, id string) []string {
	var out []string
	for _, k := range w.keys(yuTrashBucket) {
		if strings.HasPrefix(k, id+"/") {
			out = append(out, strings.TrimPrefix(k, id+"/"))
		}
	}
	return out
}

func TestYuTrashItemsMovesIntoTrash(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("docs", "a.txt", "dir/", "dir/x.txt", "dir/y.txt", "keep.txt")
	tr := newTestYuTrash(w, &now)

	p := &yuNopProgress{}
	entries, objects, err := tr.TrashItems(ctx, w.as(), "docs", []string{"a.txt", "dir/", "missing.txt"}, "alice", p)
	if err != nil || entries != 2 || objects != 4 || p.total != 4 || p.done != 4 {
		t.Fatalf("entries=%d objects=%d err=%v progress=%+v", entries, objects, err, p)
	}
	if !reflect.DeepEqual(w.keys("docs"), []string{"keep.txt"}) {
		t.Fatalf("originals should be gone: %v", w.keys("docs"))
	}
	list, _ := tr.List(ctx, "alice", false)
	if len(list) != 2 {
		t.Fatalf("expected 2 entries, got %+v", list)
	}
	var folder yuTrashEntry
	for _, e := range list {
		if e.Path == "dir/" {
			folder = e
		}
	}
	if folder.Kind != "item" || !folder.IsFolder || folder.Name != "dir" || folder.Count != 2 || folder.DeletedBy != "alice" ||
		!folder.ExpiresAt.Equal(now.Add(7*24*time.Hour)) {
		t.Fatalf("unexpected folder entry: %+v", folder)
	}
	if got := yuTrashKeys(w, folder.ID); !reflect.DeepEqual(got, []string{"dir/", "dir/x.txt", "dir/y.txt"}) {
		t.Fatalf("trash copies: %v", got)
	}
}

func TestYuTrashItemsRollsBackWhenDeleteDenied(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("docs", "locked/a.txt", "locked/b.txt", "mixed/ok.txt", "mixed/no.txt")
	tr := newTestYuTrash(w, &now)
	user := w.as("delete:docs/locked/", "delete:docs/mixed/no")

	_, _, err := tr.TrashItems(ctx, user, "docs", []string{"locked/"}, "bob", &yuNopProgress{})
	if yuStatusOf(err) != 403 {
		t.Fatalf("expected 403, got %v", err)
	}
	if len(w.keys(yuTrashBucket)) != 0 {
		t.Fatalf("trash copies must be removed on rollback: %v", w.keys(yuTrashBucket))
	}
	if list, _ := tr.List(ctx, "bob", true); len(list) != 0 {
		t.Fatalf("index entry must be removed on rollback: %+v", list)
	}
	if len(w.keys("docs")) != 4 {
		t.Fatalf("originals must stay: %v", w.keys("docs"))
	}

	// 部分被拒：删成功的留在回收站，被拒的仍在原处
	entries, objects, err := tr.TrashItems(ctx, user, "docs", []string{"mixed/"}, "bob", &yuNopProgress{})
	if yuStatusOf(err) != 403 || entries != 1 || objects != 1 {
		t.Fatalf("partial: entries=%d objects=%d err=%v", entries, objects, err)
	}
	list, _ := tr.List(ctx, "bob", false)
	if len(list) != 1 || list[0].Count != 1 {
		t.Fatalf("partial entry: %+v", list)
	}
	if got := yuTrashKeys(w, list[0].ID); !reflect.DeepEqual(got, []string{"mixed/ok.txt"}) {
		t.Fatalf("only deleted objects should stay in trash: %v", got)
	}
	if !strings.Contains(strings.Join(w.keys("docs"), ","), "mixed/no.txt") {
		t.Fatal("denied object must remain")
	}
}

func TestYuTrashBucket(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("old", "a.txt", "dir/b.txt")
	tr := newTestYuTrash(w, &now)

	n, err := tr.TrashBucket(ctx, w.as(), "old", "alice", &yuNopProgress{})
	if err != nil || n != 2 || w.hasBucket("old") {
		t.Fatalf("n=%d err=%v exists=%v", n, err, w.hasBucket("old"))
	}
	list, _ := tr.List(ctx, "alice", false)
	if len(list) != 1 || list[0].Kind != "bucket" || list[0].Name != "old" || !list[0].IsFolder {
		t.Fatalf("bucket entry: %+v", list)
	}

	// 删桶被拒：对象复制回去，条目撤销
	w.put("kept", "a.txt", "b.txt")
	_, err = tr.TrashBucket(ctx, w.as("removebucket:kept"), "kept", "bob", &yuNopProgress{})
	if yuStatusOf(err) != 403 {
		t.Fatalf("expected 403, got %v", err)
	}
	if !reflect.DeepEqual(w.keys("kept"), []string{"a.txt", "b.txt"}) {
		t.Fatalf("objects must be put back: %v", w.keys("kept"))
	}
	if list, _ := tr.List(ctx, "bob", false); len(list) != 0 {
		t.Fatalf("entry must be dropped: %+v", list)
	}
}

func TestYuTrashVisibilityAndOwnership(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("docs", "a.txt", "b.txt")
	tr := newTestYuTrash(w, &now)
	_, _, _ = tr.TrashItems(ctx, w.as(), "docs", []string{"a.txt"}, "alice", &yuNopProgress{})
	_, _, _ = tr.TrashItems(ctx, w.as(), "docs", []string{"b.txt"}, "bob", &yuNopProgress{})

	if list, _ := tr.List(ctx, "alice", false); len(list) != 1 || list[0].DeletedBy != "alice" {
		t.Fatalf("alice should only see her entry: %+v", list)
	}
	all, _ := tr.List(ctx, "admin", true)
	if len(all) != 2 {
		t.Fatalf("admin should see all: %+v", all)
	}
	var bobs yuTrashEntry
	for _, e := range all {
		if e.DeletedBy == "bob" {
			bobs = e
		}
	}
	if _, _, err := tr.PlanRestore(ctx, bobs.ID, "", "alice", false); yuStatusOf(err) != 403 {
		t.Fatalf("alice must not restore bob's entry: %v", err)
	}
	if _, err := tr.Purge(ctx, bobs.ID, "alice", false); yuStatusOf(err) != 403 {
		t.Fatalf("alice must not purge bob's entry: %v", err)
	}
	if _, _, err := tr.PlanRestore(ctx, "nope", "", "admin", true); yuStatusOf(err) != 404 {
		t.Fatalf("unknown id should be 404: %v", err)
	}

	n, err := tr.Empty(ctx, "alice", false)
	if err != nil || n != 1 {
		t.Fatalf("alice empties only hers: n=%d err=%v", n, err)
	}
	if all, _ = tr.List(ctx, "admin", true); len(all) != 1 || all[0].DeletedBy != "bob" {
		t.Fatalf("bob's entry must remain: %+v", all)
	}
	if _, err := tr.Purge(ctx, bobs.ID, "admin", true); err != nil {
		t.Fatal(err)
	}
	if len(w.keys(yuTrashBucket)) != 0 {
		t.Fatalf("trash bucket should be empty: %v", w.keys(yuTrashBucket))
	}
}

func TestYuTrashRestore(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("docs", "r.pdf", "dir/x.txt")
	tr := newTestYuTrash(w, &now)
	_, _, _ = tr.TrashItems(ctx, w.as(), "docs", []string{"r.pdf", "dir/"}, "alice", &yuNopProgress{})
	ids := map[string]string{}
	list, _ := tr.List(ctx, "alice", false)
	for _, e := range list {
		ids[e.Path] = e.ID
	}

	// 原位置空闲：直接恢复
	e, target, err := tr.PlanRestore(ctx, ids["dir/"], "", "alice", false)
	if err != nil || target != "dir/" {
		t.Fatalf("plan: %v %q", err, target)
	}
	if n, err := tr.Restore(ctx, e, target, &yuNopProgress{}); err != nil || n != 1 {
		t.Fatalf("restore: n=%d err=%v", n, err)
	}
	if !strings.Contains(strings.Join(w.keys("docs"), ","), "dir/x.txt") || len(yuTrashKeys(w, ids["dir/"])) != 0 {
		t.Fatalf("restored: docs=%v", w.keys("docs"))
	}

	// 原位置被占用：409 带建议名，rename 换名，overwrite 覆盖
	w.put("docs", "r.pdf")
	_, _, err = tr.PlanRestore(ctx, ids["r.pdf"], "", "alice", false)
	var se *yuStorageErr
	if !errors.As(err, &se) || se.Status != 409 || se.Extra["suggestion"] != "r (1).pdf" {
		t.Fatalf("expected 409 with suggestion, got %v", err)
	}
	e, target, err = tr.PlanRestore(ctx, ids["r.pdf"], "rename", "alice", false)
	if err != nil || target != "r (1).pdf" {
		t.Fatalf("rename plan: %v %q", err, target)
	}
	if _, err := tr.Restore(ctx, e, target, &yuNopProgress{}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w.keys("docs"), []string{"dir/x.txt", "r (1).pdf", "r.pdf"}) {
		t.Fatalf("after rename restore: %v", w.keys("docs"))
	}
	if list, _ := tr.List(ctx, "alice", false); len(list) != 0 {
		t.Fatalf("restored entries leave the index: %+v", list)
	}
	if _, _, err := tr.PlanRestore(ctx, "x", "bogus", "alice", false); yuStatusOf(err) != 400 {
		t.Fatalf("bad mode should be 400: %v", err)
	}
}

func TestYuTrashRestoreBucket(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("old", "a.txt")
	tr := newTestYuTrash(w, &now)
	_, _ = tr.TrashBucket(ctx, w.as(), "old", "alice", &yuNopProgress{})
	list, _ := tr.List(ctx, "alice", false)
	id := list[0].ID

	// 同名桶已重建且不为空：只能合并恢复
	w.put("old", "new.txt")
	if _, _, err := tr.PlanRestore(ctx, id, "", "alice", false); yuStatusOf(err) != 409 {
		t.Fatalf("expected 409, got %v", err)
	}
	e, target, err := tr.PlanRestore(ctx, id, "overwrite", "alice", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tr.Restore(ctx, e, target, &yuNopProgress{}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w.keys("old"), []string{"a.txt", "new.txt"}) {
		t.Fatalf("merged: %v", w.keys("old"))
	}

	// 桶不存在时重建
	w.put("gone", "z.txt")
	_, _ = tr.TrashBucket(ctx, w.as(), "gone", "alice", &yuNopProgress{})
	list, _ = tr.List(ctx, "alice", false)
	e, target, _ = tr.PlanRestore(ctx, list[0].ID, "", "alice", false)
	if _, err := tr.Restore(ctx, e, target, &yuNopProgress{}); err != nil || !reflect.DeepEqual(w.keys("gone"), []string{"z.txt"}) {
		t.Fatalf("recreate: err=%v keys=%v", err, w.keys("gone"))
	}
}

func TestYuTrashPurgeExpired(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("docs", "old.txt", "new.txt")
	tr := newTestYuTrash(w, &now)
	_, _, _ = tr.TrashItems(ctx, w.as(), "docs", []string{"old.txt"}, "alice", &yuNopProgress{})
	now = now.Add(3 * 24 * time.Hour)
	_, _, _ = tr.TrashItems(ctx, w.as(), "docs", []string{"new.txt"}, "alice", &yuNopProgress{})
	// 没有索引的孤儿目录（比如写索引前进程退出）按 id 里的时间清理
	w.put(yuTrashBucket, "20261101000000-abcdef/orphan.txt")
	now = now.Add(5 * 24 * time.Hour)

	n, err := tr.PurgeExpired(ctx)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	list, _ := tr.List(ctx, "alice", false)
	if len(list) != 1 || list[0].Path != "new.txt" {
		t.Fatalf("only the fresh entry stays: %+v", list)
	}
	for _, k := range w.keys(yuTrashBucket) {
		if !strings.HasPrefix(k, list[0].ID+"/") {
			t.Fatalf("stale object left in trash: %s", k)
		}
	}
}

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
	"fmt"
	"strings"
	"testing"
	"time"
)

func newTestYuAudit(now *time.Time) (*yuAudit, *yuMemMeta) {
	meta := newYuMemMeta()
	a := newYuAudit(meta)
	a.now = func() time.Time { return *now }
	return a, meta
}

func TestYuAuditMergesConsecutiveUploads(t *testing.T) {
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.Local)
	a, _ := newTestYuAudit(&now)
	a.Record(yuAuditEntry{Action: "upload", User: "alice", Bucket: "docs", Paths: []string{"a.txt"}})
	now = now.Add(3 * time.Second)
	a.Record(yuAuditEntry{Action: "upload", User: "alice", Bucket: "docs", Paths: []string{"b.txt"}})
	now = now.Add(3 * time.Second)
	a.Record(yuAuditEntry{Action: "upload", User: "bob", Bucket: "docs", Paths: []string{"c.txt"}})
	now = now.Add(30 * time.Second)
	a.Record(yuAuditEntry{Action: "upload", User: "bob", Bucket: "docs", Paths: []string{"d.txt"}})

	items, err := a.Query(context.Background(), yuAuditFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 entries after merging, got %d: %+v", len(items), items)
	}
	alice := items[2]
	if alice.User != "alice" || alice.Count != 2 || strings.Join(alice.Paths, ",") != "a.txt,b.txt" {
		t.Fatalf("alice uploads should merge: %+v", alice)
	}
	if alice.Name != "alice" {
		t.Fatalf("name should default to user: %+v", alice)
	}
}

func TestYuAuditCapsPaths(t *testing.T) {
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.Local)
	a, _ := newTestYuAudit(&now)
	var paths []string
	for i := 0; i < 80; i++ {
		paths = append(paths, fmt.Sprintf("f%d", i))
	}
	a.Record(yuAuditEntry{Action: "delete", User: "alice", Paths: paths})
	a.Record(yuAuditEntry{Action: "upload", User: "alice", Paths: paths[:40]})
	a.Record(yuAuditEntry{Action: "upload", User: "alice", Paths: paths[40:]})
	items, _ := a.Query(context.Background(), yuAuditFilter{Limit: 10})
	if len(items) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(items))
	}
	for _, e := range items {
		if len(e.Paths) != yuAuditMaxPaths || e.Count != 80 {
			t.Fatalf("paths should be capped at %d with full count: len=%d count=%d", yuAuditMaxPaths, len(e.Paths), e.Count)
		}
	}
}

func TestYuAuditFlushWritesDailyFilesAndQueryFilters(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 28, 23, 59, 0, 0, time.Local)
	a, meta := newTestYuAudit(&now)
	a.Record(yuAuditEntry{Action: "mkdir", User: "alice", Bucket: "docs", Paths: []string{"reports/"}})
	now = now.Add(2 * time.Minute)
	a.Record(yuAuditEntry{Action: "delete", User: "bob", Bucket: "media", Paths: []string{"x.png"}, Detail: "cleanup"})
	a.Record(yuAuditEntry{Action: "download", User: "alice", Bucket: "docs", Paths: []string{"reports/q4.pdf"}})
	if err := a.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	names, _ := meta.List(ctx, "audit/")
	if strings.Join(names, ",") != "audit/2026-11-28.jsonl,audit/2026-11-29.jsonl" {
		t.Fatalf("unexpected audit files: %v", names)
	}
	a.Record(yuAuditEntry{Action: "rename", User: "alice", Bucket: "docs", Paths: []string{"a"}})

	all, _ := a.Query(ctx, yuAuditFilter{Limit: 100})
	if len(all) != 4 || all[0].Action != "rename" || all[3].Action != "mkdir" {
		t.Fatalf("expected newest first including unflushed buffer: %+v", all)
	}
	cases := []struct {
		f    yuAuditFilter
		want string
	}{
		{yuAuditFilter{Bucket: "docs"}, "rename,download,mkdir"},
		{yuAuditFilter{User: "BO"}, "delete"},
		{yuAuditFilter{Owner: "alice"}, "rename,download,mkdir"},
		{yuAuditFilter{Owner: "ali"}, ""},
		{yuAuditFilter{Action: "delete"}, "delete"},
		{yuAuditFilter{Q: "q4"}, "download"},
		{yuAuditFilter{Q: "CLEAN"}, "delete"},
		{yuAuditFilter{Limit: 2}, "rename,download"},
	}
	for _, c := range cases {
		if c.f.Limit == 0 {
			c.f.Limit = 100
		}
		items, err := a.Query(ctx, c.f)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range items {
			got = append(got, e.Action)
		}
		if strings.Join(got, ",") != c.want {
			t.Errorf("filter %+v: got %v, want %s", c.f, got, c.want)
		}
	}
}

func TestYuAuditFlushAppendsToExistingFile(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	a, meta := newTestYuAudit(&now)
	a.Record(yuAuditEntry{Action: "mkdir", User: "alice"})
	_ = a.Flush(ctx)
	a.Record(yuAuditEntry{Action: "rename", User: "alice"})
	_ = a.Flush(ctx)
	data, _ := meta.Read(ctx, "audit/2026-11-29.jsonl")
	if lines := strings.Count(string(data), "\n"); lines != 2 {
		t.Fatalf("expected 2 lines, got %d: %s", lines, data)
	}
}

func TestYuAuditPrune(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	a, meta := newTestYuAudit(&now)
	for _, day := range []string{"2026-08-01", "2026-08-31", "2026-09-01", "2026-11-29"} {
		_ = meta.Write(ctx, "audit/"+day+".jsonl", []byte("{}\n"))
	}
	if err := a.Prune(ctx, 90); err != nil {
		t.Fatal(err)
	}
	names, _ := meta.List(ctx, "audit/")
	if strings.Join(names, ",") != "audit/2026-08-31.jsonl,audit/2026-09-01.jsonl,audit/2026-11-29.jsonl" {
		t.Fatalf("unexpected files after prune: %v", names)
	}
}

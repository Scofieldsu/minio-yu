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

package cmd

import (
	"context"
	"testing"
	"time"
)

func yuWaitStats(t *testing.T, s *yuStats, visible []string) map[string]yuUsage {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		out, _, computing := s.Snapshot(context.Background(), visible, "")
		if !computing {
			return out
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("stats still computing")
	return nil
}

func TestYuStatsScannedThenRefresh(t *testing.T) {
	ctx := context.Background()
	w := newYuFakeWorld()
	w.put("docs", "a.txt", "dir/", "dir/bb.txt")
	scanAt := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	s := newYuStats(w.root())
	s.scanned = func(context.Context) (map[string]yuUsage, time.Time, error) {
		return map[string]yuUsage{"docs": {Size: 1, Count: 1}, "other": {Size: 99, Count: 9}}, scanAt, nil
	}
	s.now = func() time.Time { return scanAt.Add(time.Hour) }

	out, at, computing := s.Snapshot(ctx, []string{"docs"}, "")
	if computing || out["docs"] != (yuUsage{Size: 1, Count: 1}) || at == nil || !at.Equal(scanAt) {
		t.Fatalf("scanned snapshot: %+v %v %v", out, at, computing)
	}
	if _, leaked := out["other"]; leaked {
		t.Fatal("invisible bucket must not be returned")
	}

	if _, _, computing = s.Snapshot(ctx, []string{"docs"}, "docs"); !computing {
		t.Fatal("refresh should start computing")
	}
	out = yuWaitStats(t, s, []string{"docs"})
	want := yuUsage{Size: int64(len("a.txt") + len("dir/bb.txt")), Count: 2}
	if out["docs"] != want {
		t.Fatalf("recounted usage = %+v, want %+v", out["docs"], want)
	}
}

func TestYuStatsCountsUnscannedBucket(t *testing.T) {
	w := newYuFakeWorld()
	w.put("fresh", "x.bin")
	s := newYuStats(w.root())
	s.scanned = func(context.Context) (map[string]yuUsage, time.Time, error) {
		return map[string]yuUsage{}, time.Time{}, nil
	}
	out := yuWaitStats(t, s, []string{"fresh"})
	if out["fresh"] != (yuUsage{Size: int64(len("x.bin")), Count: 1}) {
		t.Fatalf("unscanned bucket should be counted: %+v", out)
	}
}

func TestYuTrashUsage(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("docs", "a.txt", "b.txt")
	tr := newTestYuTrash(w, &now)
	if _, _, err := tr.TrashItems(ctx, w.as(), "docs", []string{"a.txt"}, "alice", &yuNopProgress{}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tr.TrashItems(ctx, w.as(), "docs", []string{"b.txt"}, "bob", &yuNopProgress{}); err != nil {
		t.Fatal(err)
	}
	mine, _ := tr.Usage(ctx, "alice", false)
	all, _ := tr.Usage(ctx, "alice", true)
	if mine != (yuUsage{Size: 5, Count: 1}) || all != (yuUsage{Size: 10, Count: 2}) {
		t.Fatalf("mine=%+v all=%+v", mine, all)
	}
}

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
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	yuAuditDir       = "audit/"
	yuAuditDayLayout = "2006-01-02"
	yuAuditMaxPaths  = 50
	yuAuditMaxBuffer = 200
	// 落盘失败时最多在内存里攒这么多条，超出丢最旧的
	yuAuditMaxPending = 10000
	yuAuditMergeGap   = 10 * time.Second
)

var yuAuditActions = []string{
	"upload", "download", "zip", "delete", "purge", "restore", "move", "copy", "rename", "mkdir",
	"bucket_create", "bucket_delete", "share_create", "share_revoke", "share_download",
}

type yuAuditEntry struct {
	TS     time.Time `json:"ts"`
	Action string    `json:"action"`
	User   string    `json:"user"`
	Name   string    `json:"name"`
	IP     string    `json:"ip"`
	Bucket string    `json:"bucket"`
	Paths  []string  `json:"paths"`
	Count  int       `json:"count"`
	Detail string    `json:"detail"`
}

type yuAuditFilter struct {
	Bucket string
	Action string
	// User 按操作人模糊匹配（不区分大小写）
	User string
	// Owner 非空时只返回该操作人的记录（普通用户由服务端强制）
	Owner string
	// Q 匹配路径与说明
	Q     string
	Limit int
}

type yuAudit struct {
	meta    yuMeta
	now     func() time.Time
	mu      sync.Mutex
	buf     []yuAuditEntry
	flushMu sync.Mutex
	kick    chan struct{}
}

func newYuAudit(meta yuMeta) *yuAudit {
	return &yuAudit{meta: meta, now: time.Now, kick: make(chan struct{}, 1)}
}

func yuAuditCap(paths []string) []string {
	if len(paths) > yuAuditMaxPaths {
		return append([]string(nil), paths[:yuAuditMaxPaths]...)
	}
	return append([]string(nil), paths...)
}

// Record 写入缓冲；同一人同一桶 10 秒内的连续上传合并成一条
func (a *yuAudit) Record(e yuAuditEntry) {
	if e.TS.IsZero() {
		e.TS = a.now()
	}
	if e.Count == 0 {
		e.Count = len(e.Paths)
	}
	if e.Name == "" {
		e.Name = e.User
	}
	if e.Paths == nil {
		e.Paths = []string{}
	}
	a.mu.Lock()
	if n := len(a.buf); n > 0 && e.Action == "upload" {
		last := &a.buf[n-1]
		if last.Action == "upload" && last.User == e.User && last.Bucket == e.Bucket && last.IP == e.IP &&
			e.TS.Sub(last.TS) <= yuAuditMergeGap &&
			last.TS.Local().Format(yuAuditDayLayout) == e.TS.Local().Format(yuAuditDayLayout) {
			last.Paths = yuAuditCap(append(last.Paths, e.Paths...))
			last.Count += e.Count
			last.TS = e.TS
			a.mu.Unlock()
			return
		}
	}
	e.Paths = yuAuditCap(e.Paths)
	a.buf = append(a.buf, e)
	full := len(a.buf) >= yuAuditMaxBuffer
	a.mu.Unlock()
	if full {
		select {
		case a.kick <- struct{}{}:
		default:
		}
	}
}

// Flush 把缓冲按天追加到 audit/<YYYY-MM-DD>.jsonl
func (a *yuAudit) Flush(ctx context.Context) error {
	a.flushMu.Lock()
	defer a.flushMu.Unlock()
	a.mu.Lock()
	batch := a.buf
	a.buf = nil
	a.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}

	byDay := map[string][]yuAuditEntry{}
	var days []string
	for _, e := range batch {
		day := e.TS.Local().Format(yuAuditDayLayout)
		if _, ok := byDay[day]; !ok {
			days = append(days, day)
		}
		byDay[day] = append(byDay[day], e)
	}
	var failed []yuAuditEntry
	var firstErr error
	for _, day := range days {
		if err := a.appendDay(ctx, day, byDay[day]); err != nil {
			failed = append(failed, byDay[day]...)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	if len(failed) > 0 {
		a.mu.Lock()
		a.buf = append(failed, a.buf...)
		if over := len(a.buf) - yuAuditMaxPending; over > 0 {
			a.buf = a.buf[over:]
		}
		a.mu.Unlock()
	}
	return firstErr
}

func (a *yuAudit) appendDay(ctx context.Context, day string, entries []yuAuditEntry) error {
	name := yuAuditDir + day + ".jsonl"
	unlock, err := a.meta.Lock(ctx, name)
	if err != nil {
		return err
	}
	defer unlock()
	old, err := a.meta.Read(ctx, name)
	if err != nil && !errors.Is(err, errConfigNotFound) {
		return err
	}
	var buf bytes.Buffer
	buf.Write(old)
	enc := json.NewEncoder(&buf)
	for _, e := range entries {
		if err := enc.Encode(e); err != nil {
			return err
		}
	}
	return a.meta.Write(ctx, name, buf.Bytes())
}

func (f yuAuditFilter) match(e yuAuditEntry) bool {
	if f.Bucket != "" && e.Bucket != f.Bucket {
		return false
	}
	if f.Action != "" && e.Action != f.Action {
		return false
	}
	if f.Owner != "" && e.User != f.Owner {
		return false
	}
	if f.User != "" {
		u := strings.ToLower(f.User)
		if !strings.Contains(strings.ToLower(e.User), u) && !strings.Contains(strings.ToLower(e.Name), u) {
			return false
		}
	}
	if f.Q != "" {
		q := strings.ToLower(f.Q)
		hit := strings.Contains(strings.ToLower(e.Detail), q)
		for _, p := range e.Paths {
			if hit {
				break
			}
			hit = strings.Contains(strings.ToLower(p), q)
		}
		if !hit {
			return false
		}
	}
	return true
}

// Query 新的在前，包含尚未落盘的缓冲
func (a *yuAudit) Query(ctx context.Context, f yuAuditFilter) ([]yuAuditEntry, error) {
	if f.Limit <= 0 {
		f.Limit = 200
	}
	out := []yuAuditEntry{}
	a.mu.Lock()
	pending := append([]yuAuditEntry(nil), a.buf...)
	a.mu.Unlock()
	for i := len(pending) - 1; i >= 0 && len(out) < f.Limit; i-- {
		if f.match(pending[i]) {
			out = append(out, pending[i])
		}
	}
	if len(out) >= f.Limit {
		return out, nil
	}

	names, err := a.meta.List(ctx, yuAuditDir)
	if err != nil {
		return out, err
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for _, name := range names {
		data, err := a.meta.Read(ctx, name)
		if errors.Is(err, errConfigNotFound) {
			continue
		}
		if err != nil {
			return out, err
		}
		var day []yuAuditEntry
		sc := bufio.NewScanner(bytes.NewReader(data))
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			var e yuAuditEntry
			if json.Unmarshal(sc.Bytes(), &e) == nil {
				day = append(day, e)
			}
		}
		for i := len(day) - 1; i >= 0; i-- {
			if f.match(day[i]) {
				out = append(out, day[i])
				if len(out) >= f.Limit {
					return out, nil
				}
			}
		}
	}
	return out, nil
}

// Prune 删除早于 keepDays 天的日志文件
func (a *yuAudit) Prune(ctx context.Context, keepDays int) error {
	if keepDays <= 0 {
		return nil
	}
	cutoff := a.now().AddDate(0, 0, -keepDays).Format(yuAuditDayLayout)
	names, err := a.meta.List(ctx, yuAuditDir)
	if err != nil {
		return err
	}
	for _, name := range names {
		day := strings.TrimSuffix(strings.TrimPrefix(name, yuAuditDir), ".jsonl")
		if len(day) == len(yuAuditDayLayout) && day < cutoff {
			if err := a.meta.Delete(ctx, name); err != nil {
				return err
			}
		}
	}
	return nil
}

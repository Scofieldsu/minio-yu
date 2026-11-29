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
	"sync"
	"time"
)

// 手动重算时单桶最多列举的对象数，超过就放弃并继续用扫描器的结果
const yuStatsMaxObjects = 1_000_000

type yuUsage struct {
	Size  int64 `json:"size"`
	Count int64 `json:"count"`
}

type yuStatsResult struct {
	Buckets       map[string]yuUsage `json:"buckets"`
	Trash         yuUsage            `json:"trash"`
	Total         yuUsage            `json:"total"`
	Computing     bool               `json:"computing"`
	UpdatedAt     *time.Time         `json:"updated_at"`
	RetentionDays int                `json:"retention_days"`
}

type yuCounted struct {
	usage yuUsage
	at    time.Time
}

// yuStats 默认用后台扫描器的用量缓存（几分钟一更新）；用户点刷新或新建的桶还没被扫到时，
// 用 root 客户端列举重算，哪个时间新用哪个
type yuStats struct {
	mu      sync.Mutex
	counted map[string]yuCounted
	running map[string]bool
	root    yuS3
	scanned func(ctx context.Context) (map[string]yuUsage, time.Time, error)
	now     func() time.Time
}

func newYuStats(root yuS3) *yuStats {
	return &yuStats{
		counted: map[string]yuCounted{},
		running: map[string]bool{},
		root:    root,
		scanned: yuScannedUsage,
		now:     time.Now,
	}
}

func yuScannedUsage(ctx context.Context) (map[string]yuUsage, time.Time, error) {
	objAPI := newObjectLayerFn()
	if objAPI == nil {
		return nil, time.Time{}, errServerNotInitialized
	}
	info, err := loadDataUsageFromBackend(ctx, objAPI)
	if err != nil {
		return nil, time.Time{}, err
	}
	out := make(map[string]yuUsage, len(info.BucketsUsage))
	for name, u := range info.BucketsUsage {
		out[name] = yuUsage{Size: int64(u.Size), Count: int64(u.ObjectsCount)}
	}
	return out, info.LastUpdate, nil
}

// Snapshot visible 是当前用户可见的桶；refresh 为 "all" 或某个桶名时在后台重算
func (s *yuStats) Snapshot(ctx context.Context, visible []string, refresh string) (map[string]yuUsage, *time.Time, bool) {
	scanned, scannedAt, err := s.scanned(ctx)
	if err != nil {
		scanned = nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]yuUsage, len(visible))
	var oldest time.Time
	computing := false
	for _, b := range visible {
		u, ok := scanned[b]
		at := scannedAt
		if c, has := s.counted[b]; has && (!ok || c.at.After(scannedAt)) {
			u, at, ok = c.usage, c.at, true
		}
		if refresh == "all" || refresh == b || !ok {
			s.startLocked(b)
		}
		if ok {
			out[b] = u
			if oldest.IsZero() || at.Before(oldest) {
				oldest = at
			}
		}
		computing = computing || s.running[b]
	}
	if oldest.IsZero() {
		return out, nil, computing
	}
	return out, &oldest, computing
}

// Forget 桶删除后丢掉重算结果
func (s *yuStats) Forget(bucket string) {
	s.mu.Lock()
	delete(s.counted, bucket)
	s.mu.Unlock()
}

func (s *yuStats) startLocked(bucket string) {
	if s.running[bucket] {
		return
	}
	s.running[bucket] = true
	go func() {
		u, err := s.count(bucket)
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.running, bucket)
		if err == nil {
			s.counted[bucket] = yuCounted{usage: u, at: s.now()}
		}
	}()
}

func (s *yuStats) count(bucket string) (yuUsage, error) {
	ctx, cancel := context.WithTimeout(GlobalContext, 10*time.Minute)
	defer cancel()
	var u yuUsage
	tooMany := false
	err := s.root.Walk(ctx, bucket, "", true, func(o yuObj) bool {
		if !o.IsDir {
			u.Size += o.Size
			u.Count++
		}
		tooMany = u.Count > yuStatsMaxObjects
		return !tooMany
	})
	if err == nil && tooMany {
		err = context.DeadlineExceeded
	}
	return u, err
}

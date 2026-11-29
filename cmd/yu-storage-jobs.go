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
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// yuJob 后台任务快照：删除、移动、复制、恢复、删桶统一走这里，
// 3 秒内完成直接返回结果，否则前端拿 id 轮询
type yuJob struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Status string `json:"status"` // running | done | error
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Note   string `json:"note"`
	Result any    `json:"result"`
	Error  string `json:"error"`
}

type yuProgress interface {
	SetTotal(n int)
	Step()
}

type yuJobState struct {
	job      yuJob
	finished time.Time
}

type yuJobs struct {
	mu   sync.Mutex
	jobs map[string]*yuJobState
	wait time.Duration
	keep time.Duration
	now  func() time.Time
}

func newYuJobs() *yuJobs {
	return &yuJobs{
		jobs: map[string]*yuJobState{},
		wait: 3 * time.Second,
		keep: 10 * time.Minute,
		now:  time.Now,
	}
}

func yuRandHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

type yuJobProgress struct {
	s  *yuJobs
	st *yuJobState
}

func (p yuJobProgress) SetTotal(n int) {
	p.s.mu.Lock()
	p.st.job.Total = n
	p.s.mu.Unlock()
}

func (p yuJobProgress) Step() {
	p.s.mu.Lock()
	p.st.job.Done++
	p.s.mu.Unlock()
}

// Run 在后台执行 fn，最多等 s.wait；fn 不能依赖请求的 context
func (s *yuJobs) Run(kind string, fn func(p yuProgress) (any, error)) yuJob {
	st := &yuJobState{job: yuJob{ID: yuRandHex(8), Kind: kind, Status: "running"}}
	s.mu.Lock()
	s.gcLocked()
	s.jobs[st.job.ID] = st
	s.mu.Unlock()

	done := make(chan struct{})
	go func() {
		defer close(done)
		var (
			res any
			err error
		)
		func() {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("内部错误：%v", r)
				}
			}()
			res, err = fn(yuJobProgress{s, st})
		}()
		s.mu.Lock()
		if err != nil {
			st.job.Status = "error"
			st.job.Error = err.Error()
		} else {
			st.job.Status = "done"
			st.job.Result = res
		}
		st.finished = s.now()
		s.mu.Unlock()
	}()

	timer := time.NewTimer(s.wait)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return st.job
}

func (s *yuJobs) Get(id string) (yuJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gcLocked()
	st, ok := s.jobs[id]
	if !ok {
		return yuJob{}, false
	}
	return st.job, true
}

func (s *yuJobs) gcLocked() {
	now := s.now()
	for id, st := range s.jobs {
		if !st.finished.IsZero() && now.Sub(st.finished) > s.keep {
			delete(s.jobs, id)
		}
	}
}

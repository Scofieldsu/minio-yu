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
	"errors"
	"testing"
	"time"
)

func TestYuJobsFastJobReturnsDone(t *testing.T) {
	s := newYuJobs()
	job := s.Run("delete", func(p yuProgress) (any, error) {
		p.SetTotal(2)
		p.Step()
		p.Step()
		return map[string]int{"objects": 2}, nil
	})
	if job.Status != "done" || job.Done != 2 || job.Total != 2 {
		t.Fatalf("unexpected job: %+v", job)
	}
	if res, ok := job.Result.(map[string]int); !ok || res["objects"] != 2 {
		t.Fatalf("unexpected result: %#v", job.Result)
	}
}

func TestYuJobsErrorAndPanic(t *testing.T) {
	s := newYuJobs()
	job := s.Run("move", func(yuProgress) (any, error) { return nil, errors.New("boom") })
	if job.Status != "error" || job.Error != "boom" {
		t.Fatalf("unexpected job: %+v", job)
	}
	job = s.Run("move", func(yuProgress) (any, error) { panic("bad") })
	if job.Status != "error" || job.Error == "" {
		t.Fatalf("panic should become an error: %+v", job)
	}
}

func TestYuJobsSlowJobRunsInBackground(t *testing.T) {
	s := newYuJobs()
	s.wait = 20 * time.Millisecond
	release := make(chan struct{})
	job := s.Run("restore", func(p yuProgress) (any, error) {
		p.SetTotal(3)
		p.Step()
		<-release
		p.Step()
		p.Step()
		return "ok", nil
	})
	if job.Status != "running" || job.ID == "" {
		t.Fatalf("expected running job, got %+v", job)
	}
	got, ok := s.Get(job.ID)
	if !ok || got.Done != 1 || got.Total != 3 {
		t.Fatalf("expected progress 1/3, got %+v (ok=%v)", got, ok)
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for {
		got, _ = s.Get(job.ID)
		if got.Status != "running" || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got.Status != "done" || got.Result != "ok" || got.Done != 3 {
		t.Fatalf("expected done job, got %+v", got)
	}
}

func TestYuJobsFinishedJobsExpire(t *testing.T) {
	s := newYuJobs()
	now := time.Now()
	s.now = func() time.Time { return now }
	job := s.Run("copy", func(yuProgress) (any, error) { return nil, nil })
	if _, ok := s.Get(job.ID); !ok {
		t.Fatal("finished job should be kept for a while")
	}
	now = now.Add(11 * time.Minute)
	if _, ok := s.Get(job.ID); ok {
		t.Fatal("finished job should expire after 10 minutes")
	}
}

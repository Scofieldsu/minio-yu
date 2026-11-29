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
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
)

// yuMemMeta 内存版 yuMeta，供单元测试使用
type yuMemMeta struct {
	mu    sync.Mutex
	files map[string][]byte
}

func newYuMemMeta() *yuMemMeta { return &yuMemMeta{files: map[string][]byte{}} }

func (m *yuMemMeta) Read(_ context.Context, name string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.files[name]
	if !ok || len(data) == 0 {
		return nil, errConfigNotFound
	}
	return append([]byte(nil), data...), nil
}

func (m *yuMemMeta) Write(_ context.Context, name string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[name] = append([]byte(nil), data...)
	return nil
}

func (m *yuMemMeta) Delete(_ context.Context, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.files, name)
	return nil
}

func (m *yuMemMeta) List(_ context.Context, prefix string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var names []string
	for name := range m.files {
		if strings.HasPrefix(name, prefix) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

func (m *yuMemMeta) Lock(context.Context, string) (func(), error) { return func() {}, nil }

// yuFakeWorld 内存版对象存储；同一个 world 可以开出 root 视图和受限的用户视图
type yuFakeWorld struct {
	mu      sync.Mutex
	buckets map[string]map[string]yuObj
	created map[string]time.Time
	now     time.Time
}

func newYuFakeWorld() *yuFakeWorld {
	return &yuFakeWorld{
		buckets: map[string]map[string]yuObj{},
		created: map[string]time.Time{},
		now:     time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC),
	}
}

// put 写入对象；key 以 / 结尾时是文件夹占位符
func (w *yuFakeWorld) put(bucket string, keys ...string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.buckets[bucket] == nil {
		w.buckets[bucket] = map[string]yuObj{}
		w.created[bucket] = w.now
	}
	for _, k := range keys {
		size := int64(len(k))
		if strings.HasSuffix(k, "/") {
			size = 0
		}
		w.buckets[bucket][k] = yuObj{Key: k, Size: size, LastModified: w.now, ETag: "etag-" + k, Meta: map[string]string{}}
	}
}

func (w *yuFakeWorld) keys(bucket string) []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []string
	for k := range w.buckets[bucket] {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (w *yuFakeWorld) hasBucket(bucket string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buckets[bucket] != nil
}

func (w *yuFakeWorld) root() *yuFakeS3 { return &yuFakeS3{w: w} }

// as 返回受限视图，deny 形如 "delete:bucket/prefix"、"removebucket:bucket"、"read:bucket"、"write:bucket/prefix"
func (w *yuFakeWorld) as(deny ...string) *yuFakeS3 { return &yuFakeS3{w: w, deny: deny} }

type yuFakeS3 struct {
	w    *yuFakeWorld
	deny []string
}

var (
	yuFakeDenied   = minio.ErrorResponse{Code: "AccessDenied", Message: "Access Denied.", StatusCode: 403}
	yuFakeNoKey    = minio.ErrorResponse{Code: "NoSuchKey", Message: "The specified key does not exist.", StatusCode: 404}
	yuFakeNoBucket = minio.ErrorResponse{Code: "NoSuchBucket", Message: "The specified bucket does not exist", StatusCode: 404}
	yuFakeExists   = minio.ErrorResponse{Code: "BucketAlreadyOwnedByYou", Message: "exists", StatusCode: 409}
)

func (s *yuFakeS3) denied(op, bucket, key string) bool {
	target := bucket + "/" + key
	for _, d := range s.deny {
		o, rule, _ := strings.Cut(d, ":")
		if o != op {
			continue
		}
		if rule == bucket || strings.HasPrefix(target, rule) {
			return true
		}
	}
	return false
}

func (s *yuFakeS3) ListBuckets(context.Context) ([]yuBucket, error) {
	s.w.mu.Lock()
	defer s.w.mu.Unlock()
	var out []yuBucket
	for name := range s.w.buckets {
		if !s.denied("read", name, "") {
			out = append(out, yuBucket{Name: name, Created: s.w.created[name]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *yuFakeS3) BucketExists(_ context.Context, bucket string) (bool, error) {
	return s.w.hasBucket(bucket), nil
}

func (s *yuFakeS3) MakeBucket(_ context.Context, bucket string) error {
	if s.denied("write", bucket, "") {
		return yuFakeDenied
	}
	s.w.mu.Lock()
	defer s.w.mu.Unlock()
	if s.w.buckets[bucket] != nil {
		return yuFakeExists
	}
	s.w.buckets[bucket] = map[string]yuObj{}
	s.w.created[bucket] = s.w.now
	return nil
}

func (s *yuFakeS3) RemoveBucket(_ context.Context, bucket string) error {
	if s.denied("removebucket", bucket, "") {
		return yuFakeDenied
	}
	s.w.mu.Lock()
	defer s.w.mu.Unlock()
	if s.w.buckets[bucket] == nil {
		return yuFakeNoBucket
	}
	if len(s.w.buckets[bucket]) > 0 {
		return minio.ErrorResponse{Code: "BucketNotEmpty", StatusCode: 409}
	}
	delete(s.w.buckets, bucket)
	return nil
}

func (s *yuFakeS3) Walk(ctx context.Context, bucket, prefix string, recursive bool, fn func(yuObj) bool) error {
	if s.denied("read", bucket, prefix) {
		return yuFakeDenied
	}
	s.w.mu.Lock()
	objs, ok := s.w.buckets[bucket]
	if !ok {
		s.w.mu.Unlock()
		return yuFakeNoBucket
	}
	var keys []string
	for k := range objs {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var out []yuObj
	seen := map[string]bool{}
	for _, k := range keys {
		rest := k[len(prefix):]
		// 和 S3 带分隔符列举一致：子目录（含其占位符）作为公共前缀出现一次，前缀自身的占位符作为对象出现
		if i := strings.Index(rest, "/"); !recursive && i >= 0 && rest != "" {
			dir := prefix + rest[:i+1]
			if !seen[dir] {
				seen[dir] = true
				out = append(out, yuObj{Key: dir, IsDir: true})
			}
			continue
		}
		o := objs[k]
		o.IsDir = strings.HasSuffix(k, "/")
		out = append(out, o)
	}
	s.w.mu.Unlock()
	for _, o := range out {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !fn(o) {
			return nil
		}
	}
	return nil
}

func (s *yuFakeS3) Stat(_ context.Context, bucket, key string) (yuObj, error) {
	if s.denied("read", bucket, key) {
		return yuObj{}, yuFakeDenied
	}
	s.w.mu.Lock()
	defer s.w.mu.Unlock()
	objs, ok := s.w.buckets[bucket]
	if !ok {
		return yuObj{}, yuFakeNoBucket
	}
	o, ok := objs[key]
	if !ok {
		return yuObj{}, yuFakeNoKey
	}
	return o, nil
}

func (s *yuFakeS3) Copy(_ context.Context, srcBucket, srcKey, dstBucket, dstKey string) error {
	if s.denied("read", srcBucket, srcKey) || s.denied("write", dstBucket, dstKey) {
		return yuFakeDenied
	}
	s.w.mu.Lock()
	defer s.w.mu.Unlock()
	src, ok := s.w.buckets[srcBucket]
	if !ok {
		return yuFakeNoBucket
	}
	dst, ok := s.w.buckets[dstBucket]
	if !ok {
		return yuFakeNoBucket
	}
	o, ok := src[srcKey]
	if !ok {
		return yuFakeNoKey
	}
	o.Key = dstKey
	dst[dstKey] = o
	return nil
}

func (s *yuFakeS3) PutEmpty(_ context.Context, bucket, key string) error {
	if s.denied("write", bucket, key) {
		return yuFakeDenied
	}
	s.w.mu.Lock()
	defer s.w.mu.Unlock()
	objs, ok := s.w.buckets[bucket]
	if !ok {
		return yuFakeNoBucket
	}
	objs[key] = yuObj{Key: key, LastModified: s.w.now, Meta: map[string]string{}}
	return nil
}

func (s *yuFakeS3) Remove(_ context.Context, bucket string, keys []string) ([]string, error) {
	s.w.mu.Lock()
	defer s.w.mu.Unlock()
	objs, ok := s.w.buckets[bucket]
	if !ok {
		return keys, yuFakeNoBucket
	}
	var failed []string
	var firstErr error
	for _, k := range keys {
		if s.denied("delete", bucket, k) {
			failed = append(failed, k)
			if firstErr == nil {
				firstErr = yuFakeDenied
			}
			continue
		}
		delete(objs, k)
	}
	return failed, firstErr
}

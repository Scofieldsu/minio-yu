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
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
)

// 回收站索引、分享记录、操作记录存在 .minio.sys/config/yu/ 下
const yuMetaPrefix = minioConfigPrefix + "/yu/"

var yuMetaLockTimeout = newDynamicTimeout(30*time.Second, 5*time.Second)

// yuMeta 存储模块的元数据读写，name 是相对 yuMetaPrefix 的路径
type yuMeta interface {
	// Read 不存在时返回 errConfigNotFound
	Read(ctx context.Context, name string) ([]byte, error)
	Write(ctx context.Context, name string, data []byte) error
	Delete(ctx context.Context, name string) error
	// List 返回 prefix 下的全部 name（升序）
	List(ctx context.Context, prefix string) ([]string, error)
	Lock(ctx context.Context, name string) (unlock func(), err error)
}

// yuObjMeta 通过对象层把元数据存进 .minio.sys
type yuObjMeta struct{}

func (yuObjMeta) objAPI() (ObjectLayer, error) {
	objAPI := newObjectLayerFn()
	if objAPI == nil {
		return nil, errServerNotInitialized
	}
	return objAPI, nil
}

func (m yuObjMeta) Read(ctx context.Context, name string) ([]byte, error) {
	objAPI, err := m.objAPI()
	if err != nil {
		return nil, err
	}
	return readConfig(ctx, objAPI, yuMetaPrefix+name)
}

func (m yuObjMeta) Write(ctx context.Context, name string, data []byte) error {
	objAPI, err := m.objAPI()
	if err != nil {
		return err
	}
	return saveConfig(ctx, objAPI, yuMetaPrefix+name, data)
}

func (m yuObjMeta) Delete(ctx context.Context, name string) error {
	objAPI, err := m.objAPI()
	if err != nil {
		return err
	}
	if err := deleteConfig(ctx, objAPI, yuMetaPrefix+name); err != nil && !errors.Is(err, errConfigNotFound) {
		return err
	}
	return nil
}

func (m yuObjMeta) List(ctx context.Context, prefix string) ([]string, error) {
	objAPI, err := m.objAPI()
	if err != nil {
		return nil, err
	}
	var names []string
	marker := ""
	for {
		res, err := objAPI.ListObjects(ctx, minioMetaBucket, yuMetaPrefix+prefix, marker, "", 1000)
		if err != nil {
			return nil, err
		}
		for _, o := range res.Objects {
			names = append(names, strings.TrimPrefix(o.Name, yuMetaPrefix))
		}
		if !res.IsTruncated || res.NextMarker == "" {
			return names, nil
		}
		marker = res.NextMarker
	}
}

func (m yuObjMeta) Lock(ctx context.Context, name string) (func(), error) {
	objAPI, err := m.objAPI()
	if err != nil {
		return nil, err
	}
	// 不能与文档对象同名：对象层读写该对象时自己也要加锁，同名会等到超时
	lk := objAPI.NewNSLock(minioMetaBucket, yuMetaPrefix+name+".lock")
	lkctx, err := lk.GetLock(ctx, yuMetaLockTimeout)
	if err != nil {
		return nil, err
	}
	return func() { lk.Unlock(lkctx) }, nil
}

// errYuSkipWrite 让 yuMetaUpdateJSON 的回调表示"没有改动，不用写回"
var errYuSkipWrite = errors.New("yu meta: nothing changed")

// 读改写 JSON 文档时进程内也串行，避免同一进程里的并发更新互相覆盖
var yuMetaDocMu sync.Mutex

func yuMetaLoadJSON[T any](ctx context.Context, m yuMeta, name string) (T, error) {
	var v T
	data, err := m.Read(ctx, name)
	if errors.Is(err, errConfigNotFound) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	err = json.Unmarshal(data, &v)
	return v, err
}

func yuMetaUpdateJSON[T any](ctx context.Context, m yuMeta, name string, fn func(*T) error) error {
	yuMetaDocMu.Lock()
	defer yuMetaDocMu.Unlock()
	unlock, err := m.Lock(ctx, name)
	if err != nil {
		return err
	}
	defer unlock()
	v, err := yuMetaLoadJSON[T](ctx, m, name)
	if err != nil {
		return err
	}
	if err := fn(&v); err != nil {
		if errors.Is(err, errYuSkipWrite) {
			return nil
		}
		return err
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return m.Write(ctx, name, data)
}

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
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	yuTrashBucket   = "yu-trash"
	yuTrashIndex    = "trash.json"
	yuTrashIDLayout = "20060102150405"
)

// yuTrashEntry 回收站条目；对象放在 yu-trash/<ID>/<原 key>
type yuTrashEntry struct {
	ID            string    `json:"id"`
	Kind          string    `json:"kind"` // item | bucket
	Bucket        string    `json:"bucket"`
	Path          string    `json:"path"`
	Name          string    `json:"name"`
	IsFolder      bool      `json:"is_folder"`
	Size          int64     `json:"size"`
	Count         int       `json:"count"`
	DeletedBy     string    `json:"deleted_by"`
	DeletedByName string    `json:"deleted_by_name"`
	DeletedAt     time.Time `json:"deleted_at"`
	ExpiresAt     time.Time `json:"expires_at"`
}

// yuTrash 回收站：root 客户端读写 yu-trash，原对象的列举与删除用操作人自己的客户端
type yuTrash struct {
	meta      yuMeta
	root      yuS3
	now       func() time.Time
	retention func() time.Duration
}

func newYuTrash(meta yuMeta, root yuS3) *yuTrash {
	return &yuTrash{meta: meta, root: root, now: time.Now, retention: yuTrashRetention}
}

func yuEnvDays(name string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name))); err == nil && n > 0 {
		return n
	}
	return def
}

func yuTrashRetentionDays() int { return yuEnvDays("YU_TRASH_RETENTION_DAYS", 7) }

func yuTrashRetention() time.Duration {
	return time.Duration(yuTrashRetentionDays()) * 24 * time.Hour
}

type yuTrashObj struct {
	key  string
	size int64
}

type yuTrashItem struct {
	path    string
	objects []yuTrashObj
}

func (t *yuTrash) load(ctx context.Context) ([]yuTrashEntry, error) {
	return yuMetaLoadJSON[[]yuTrashEntry](ctx, t.meta, yuTrashIndex)
}

func (t *yuTrash) update(ctx context.Context, fn func(*[]yuTrashEntry) error) error {
	return yuMetaUpdateJSON(ctx, t.meta, yuTrashIndex, fn)
}

func (t *yuTrash) addEntry(ctx context.Context, e yuTrashEntry) error {
	return t.update(ctx, func(list *[]yuTrashEntry) error {
		*list = append([]yuTrashEntry{e}, *list...)
		return nil
	})
}

func (t *yuTrash) setEntry(ctx context.Context, e yuTrashEntry) error {
	return t.update(ctx, func(list *[]yuTrashEntry) error {
		for i := range *list {
			if (*list)[i].ID == e.ID {
				(*list)[i] = e
			}
		}
		return nil
	})
}

func (t *yuTrash) dropEntries(ctx context.Context, ids ...string) error {
	drop := map[string]bool{}
	for _, id := range ids {
		drop[id] = true
	}
	return t.update(ctx, func(list *[]yuTrashEntry) error {
		kept := (*list)[:0]
		for _, e := range *list {
			if !drop[e.ID] {
				kept = append(kept, e)
			}
		}
		*list = kept
		return nil
	})
}

func (t *yuTrash) ensureBucket(ctx context.Context) error {
	ok, err := t.root.BucketExists(ctx, yuTrashBucket)
	if err != nil || ok {
		return err
	}
	if err := t.root.MakeBucket(ctx, yuTrashBucket); err != nil && yuS3Code(err) != "BucketAlreadyOwnedByYou" {
		return err
	}
	return nil
}

func (t *yuTrash) removePrefix(ctx context.Context, prefix string) error {
	objs, err := yuList(ctx, t.root, yuTrashBucket, prefix, true)
	if err != nil {
		if yuIsNotFound(err) {
			return nil
		}
		return err
	}
	keys := make([]string, 0, len(objs))
	for _, o := range objs {
		keys = append(keys, o.Key)
	}
	_, err = t.root.Remove(ctx, yuTrashBucket, keys)
	return err
}

func (t *yuTrash) newEntry(bucket, path, kind string, objects []yuTrashObj, who string) yuTrashEntry {
	now := t.now()
	e := yuTrashEntry{
		ID:            now.Format(yuTrashIDLayout) + "-" + yuRandHex(3),
		Kind:          kind,
		Bucket:        bucket,
		Path:          path,
		Name:          yuBaseName(path),
		IsFolder:      kind == "bucket" || strings.HasSuffix(path, "/"),
		DeletedBy:     who,
		DeletedByName: who,
		DeletedAt:     now,
		ExpiresAt:     now.Add(t.retention()),
	}
	if kind == "bucket" {
		e.Name = bucket
	}
	e.Size, e.Count = yuTrashTotals(objects)
	return e
}

func yuTrashTotals(objects []yuTrashObj) (size int64, count int) {
	for _, o := range objects {
		size += o.size
		if !strings.HasSuffix(o.key, "/") {
			count++
		}
	}
	return size, count
}

// planItems 用操作人的客户端展开要删除的项，已经不存在的跳过
func (t *yuTrash) planItems(ctx context.Context, user yuS3, bucket string, paths []string) ([]yuTrashItem, error) {
	var items []yuTrashItem
	seen := map[string]bool{}
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		if err := yuCheckObjectPath(p, true); err != nil {
			return nil, err
		}
		var objs []yuTrashObj
		if strings.HasSuffix(p, "/") {
			list, err := yuList(ctx, user, bucket, p, true)
			if err != nil {
				return nil, err
			}
			for _, o := range list {
				objs = append(objs, yuTrashObj{o.Key, o.Size})
			}
		} else {
			st, err := user.Stat(ctx, bucket, p)
			if err != nil && !yuIsNotFound(err) {
				return nil, err
			}
			if err == nil {
				objs = []yuTrashObj{{p, st.Size}}
			}
		}
		if len(objs) > 0 {
			items = append(items, yuTrashItem{p, objs})
		}
	}
	return items, nil
}

// copyIn root 把对象复制进回收站；失败时清掉这一条已复制的部分
func (t *yuTrash) copyIn(ctx context.Context, bucket string, e yuTrashEntry, objects []yuTrashObj, p yuProgress) error {
	for _, o := range objects {
		if err := t.root.Copy(ctx, bucket, o.key, yuTrashBucket, e.ID+"/"+o.key); err != nil {
			_ = t.removePrefix(ctx, e.ID+"/")
			return err
		}
		p.Step()
	}
	return nil
}

// TrashItems 复制进回收站 → 写索引 → 用操作人的客户端删除原对象；删除被拒的部分从回收站撤回
func (t *yuTrash) TrashItems(ctx context.Context, user yuS3, bucket string, paths []string, who string, p yuProgress) (entries, objects int, err error) {
	items, err := t.planItems(ctx, user, bucket, paths)
	if err != nil || len(items) == 0 {
		return 0, 0, err
	}
	if err := t.ensureBucket(ctx); err != nil {
		return 0, 0, err
	}
	total := 0
	for _, it := range items {
		total += len(it.objects)
	}
	p.SetTotal(total)

	var deniedErr error
	for _, it := range items {
		e := t.newEntry(bucket, it.path, "item", it.objects, who)
		if err := t.copyIn(ctx, bucket, e, it.objects, p); err != nil {
			return entries, objects, err
		}
		if err := t.addEntry(ctx, e); err != nil {
			_ = t.removePrefix(ctx, e.ID+"/")
			return entries, objects, err
		}
		keys := make([]string, 0, len(it.objects))
		for _, o := range it.objects {
			keys = append(keys, o.key)
		}
		failed, rmErr := user.Remove(ctx, bucket, keys)
		if len(failed) == 0 {
			entries++
			objects += len(keys)
			continue
		}
		failedSet := map[string]bool{}
		trashKeys := make([]string, 0, len(failed))
		for _, k := range failed {
			failedSet[k] = true
			trashKeys = append(trashKeys, e.ID+"/"+k)
		}
		if len(failed) == len(keys) {
			_ = t.removePrefix(ctx, e.ID+"/")
			_ = t.dropEntries(ctx, e.ID)
		} else {
			_, _ = t.root.Remove(ctx, yuTrashBucket, trashKeys)
			var kept []yuTrashObj
			for _, o := range it.objects {
				if !failedSet[o.key] {
					kept = append(kept, o)
				}
			}
			e.Size, e.Count = yuTrashTotals(kept)
			_ = t.setEntry(ctx, e)
			entries++
			objects += len(kept)
		}
		if !yuIsDenied(rmErr) {
			return entries, objects, rmErr
		}
		if deniedErr == nil {
			deniedErr = yuErrf(http.StatusForbidden, "没有删除「%s」的权限", yuBaseName(failed[0]))
		}
	}
	return entries, objects, deniedErr
}

// TrashBucket 整桶移入回收站；删除对象或删桶被拒时把对象放回原处并撤销条目
func (t *yuTrash) TrashBucket(ctx context.Context, user yuS3, bucket, who string, p yuProgress) (int, error) {
	list, err := yuList(ctx, user, bucket, "", true)
	if err != nil {
		return 0, err
	}
	objs := make([]yuTrashObj, 0, len(list))
	keys := make([]string, 0, len(list))
	for _, o := range list {
		objs = append(objs, yuTrashObj{o.Key, o.Size})
		keys = append(keys, o.Key)
	}
	if err := t.ensureBucket(ctx); err != nil {
		return 0, err
	}
	p.SetTotal(len(objs))
	e := t.newEntry(bucket, "", "bucket", objs, who)
	if err := t.copyIn(ctx, bucket, e, objs, p); err != nil {
		return 0, err
	}
	if err := t.addEntry(ctx, e); err != nil {
		_ = t.removePrefix(ctx, e.ID+"/")
		return 0, err
	}
	rollback := func(cause error) (int, error) {
		// 已经删掉的对象从回收站复制回去，没删掉的保持原样
		for _, k := range keys {
			if _, err := t.root.Stat(ctx, bucket, k); yuIsNotFound(err) {
				_ = t.root.Copy(ctx, yuTrashBucket, e.ID+"/"+k, bucket, k)
			}
		}
		_ = t.removePrefix(ctx, e.ID+"/")
		_ = t.dropEntries(ctx, e.ID)
		if yuIsDenied(cause) {
			return 0, yuErrf(http.StatusForbidden, "没有删除存储桶「%s」的权限", bucket)
		}
		return 0, cause
	}
	if failed, err := user.Remove(ctx, bucket, keys); len(failed) > 0 {
		return rollback(err)
	}
	if err := user.RemoveBucket(ctx, bucket); err != nil {
		return rollback(err)
	}
	return len(objs), nil
}

// PurgeExpired 清掉到期条目；没有索引的孤儿目录按 ID 里的时间清理
func (t *yuTrash) PurgeExpired(ctx context.Context) (int, error) {
	now := t.now()
	var expired []yuTrashEntry
	err := t.update(ctx, func(list *[]yuTrashEntry) error {
		kept := (*list)[:0]
		for _, e := range *list {
			if !e.ExpiresAt.After(now) {
				expired = append(expired, e)
			} else {
				kept = append(kept, e)
			}
		}
		if len(expired) == 0 {
			return errYuSkipWrite
		}
		*list = kept
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, e := range expired {
		_ = t.removePrefix(ctx, e.ID+"/")
	}

	entries, err := t.load(ctx)
	if err != nil {
		return len(expired), err
	}
	known := map[string]bool{}
	for _, e := range entries {
		known[e.ID] = true
	}
	cutoff := now.Add(-t.retention())
	dirs, err := yuList(ctx, t.root, yuTrashBucket, "", false)
	if err != nil && !yuIsNotFound(err) {
		return len(expired), err
	}
	for _, d := range dirs {
		id := strings.TrimSuffix(d.Key, "/")
		if !d.IsDir || known[id] || len(id) < len(yuTrashIDLayout) {
			continue
		}
		ts, err := time.ParseInLocation(yuTrashIDLayout, id[:len(yuTrashIDLayout)], time.Local)
		if err == nil && ts.Before(cutoff) {
			_ = t.removePrefix(ctx, d.Key)
		}
	}
	return len(expired), nil
}

func (t *yuTrash) List(ctx context.Context, who string, admin bool) ([]yuTrashEntry, error) {
	if _, err := t.PurgeExpired(ctx); err != nil {
		return nil, err
	}
	entries, err := t.load(ctx)
	if err != nil {
		return nil, err
	}
	out := []yuTrashEntry{}
	for _, e := range entries {
		if admin || e.DeletedBy == who {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].DeletedAt.After(out[j].DeletedAt) })
	return out, nil
}

// Usage 只读索引汇总，不触发过期清理（统计接口调用频繁）
func (t *yuTrash) Usage(ctx context.Context, who string, admin bool) (yuUsage, error) {
	entries, err := t.load(ctx)
	if err != nil {
		return yuUsage{}, err
	}
	var u yuUsage
	for _, e := range entries {
		if admin || e.DeletedBy == who {
			u.Size += e.Size
			u.Count += int64(e.Count)
		}
	}
	return u, nil
}

func (t *yuTrash) find(ctx context.Context, id, who string, admin bool) (yuTrashEntry, error) {
	entries, err := t.load(ctx)
	if err != nil {
		return yuTrashEntry{}, err
	}
	for _, e := range entries {
		if e.ID == id {
			if !admin && e.DeletedBy != who {
				return yuTrashEntry{}, yuErrf(http.StatusForbidden, "只能恢复或删除自己删除的项")
			}
			return e, nil
		}
	}
	return yuTrashEntry{}, yuErrf(http.StatusNotFound, "回收站里没有这一项（可能已过期或被清除）")
}

// PlanRestore 返回条目和恢复到的路径；原位置被占用时 mode=rename 换名、overwrite 覆盖，否则 409
func (t *yuTrash) PlanRestore(ctx context.Context, id, mode, who string, admin bool) (yuTrashEntry, string, error) {
	if mode != "" && mode != "rename" && mode != "overwrite" {
		return yuTrashEntry{}, "", yuErrf(http.StatusBadRequest, "mode 只能是 rename 或 overwrite")
	}
	e, err := t.find(ctx, id, who, admin)
	if err != nil {
		return e, "", err
	}
	ok, err := t.root.BucketExists(ctx, e.Bucket)
	if err != nil || !ok {
		return e, e.Path, err
	}
	if e.Kind == "bucket" {
		occupied, err := yuPrefixExists(ctx, t.root, e.Bucket, "")
		if err != nil {
			return e, "", err
		}
		if occupied && mode != "overwrite" {
			return e, "", &yuStorageErr{
				Status: http.StatusConflict,
				Msg:    fmt.Sprintf("已经有同名存储桶「%s」且不为空，只能合并恢复", e.Bucket),
				Extra:  map[string]any{"suggestion": nil},
			}
		}
		return e, e.Path, nil
	}
	existing, sugg, err := yuExistsWithSuggestions(ctx, t.root, e.Bucket, []string{e.Path})
	if err != nil {
		return e, "", err
	}
	if len(existing) > 0 {
		switch mode {
		case "rename":
			return e, sugg[e.Path], nil
		case "":
			return e, "", &yuStorageErr{
				Status: http.StatusConflict,
				Msg:    fmt.Sprintf("原位置已存在「%s」", yuBaseName(e.Path)),
				Extra:  map[string]any{"suggestion": yuBaseName(sugg[e.Path])},
			}
		}
	}
	return e, e.Path, nil
}

func (t *yuTrash) Restore(ctx context.Context, e yuTrashEntry, target string, p yuProgress) (int, error) {
	ok, err := t.root.BucketExists(ctx, e.Bucket)
	if err != nil {
		return 0, err
	}
	if !ok {
		if err := t.root.MakeBucket(ctx, e.Bucket); err != nil && yuS3Code(err) != "BucketAlreadyOwnedByYou" {
			return 0, err
		}
	}
	prefix := e.ID + "/"
	objs, err := yuList(ctx, t.root, yuTrashBucket, prefix, true)
	if err != nil {
		return 0, err
	}
	p.SetTotal(len(objs))
	keys := make([]string, 0, len(objs))
	for _, o := range objs {
		key := o.Key[len(prefix):]
		if e.Kind != "bucket" && target != e.Path {
			key = target + key[len(e.Path):]
		}
		if err := t.root.Copy(ctx, yuTrashBucket, o.Key, e.Bucket, key); err != nil {
			return 0, err
		}
		keys = append(keys, o.Key)
		p.Step()
	}
	_, _ = t.root.Remove(ctx, yuTrashBucket, keys)
	return len(objs), t.dropEntries(ctx, e.ID)
}

func (t *yuTrash) Purge(ctx context.Context, id, who string, admin bool) (yuTrashEntry, error) {
	e, err := t.find(ctx, id, who, admin)
	if err != nil {
		return e, err
	}
	if err := t.removePrefix(ctx, e.ID+"/"); err != nil {
		return e, err
	}
	return e, t.dropEntries(ctx, e.ID)
}

// Empty 普通用户清空自己删除的条目，管理员清空全部
func (t *yuTrash) Empty(ctx context.Context, who string, admin bool) (int, error) {
	entries, err := t.List(ctx, who, admin)
	if err != nil {
		return 0, err
	}
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		if err := t.removePrefix(ctx, e.ID+"/"); err != nil {
			return 0, err
		}
		ids = append(ids, e.ID)
	}
	return len(ids), t.dropEntries(ctx, ids...)
}

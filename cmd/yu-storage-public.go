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
	"crypto/sha256"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio/pkg/yuconsoleassets"
)

const (
	yuSharePrefix     = "/api/v1/yu/share/"
	yuShareCookieDays = 30
)

var yuShareCodeRe = yuconsoleassets.ShareCodeRe

type yuShareRow struct {
	Key          string     `json:"key"`
	Name         string     `json:"name"`
	Folder       bool       `json:"folder"`
	Size         *int64     `json:"size,omitempty"`
	LastModified *time.Time `json:"lastModified,omitempty"`
}

type yuShareCrumb struct {
	Name   string `json:"name"`
	Prefix string `json:"prefix"`
}

// yuSharePage 公开分享页数据；有提取码且未验证时只给标题和有效期
type yuSharePage struct {
	Code          string         `json:"code"`
	Title         string         `json:"title"`
	Count         int            `json:"count"`
	ExpiresAt     *time.Time     `json:"expires_at"`
	NeedsPassword bool           `json:"needs_password"`
	SingleFile    bool           `json:"single_file,omitempty"`
	Prefix        string         `json:"prefix"`
	Crumbs        []yuShareCrumb `json:"crumbs"`
	Rows          []yuShareRow   `json:"rows"`
}

func yuShareSecret() []byte {
	sum := sha256.Sum256([]byte("yu-share-cookie\x00" + globalActiveCred.SecretKey))
	return sum[:]
}

type yuSharePublic struct {
	*yuStorageSvc
	w      http.ResponseWriter
	r      *http.Request
	ip     string
	client *minio.Client
	root   yuS3
}

// yuHandleShareAPI /api/v1/yu/share/{code}[/verify|/download|/zip]，免登录；
// 读对象用 root 凭证，所以每个请求都先校验在分享范围内
func yuHandleShareAPI(w http.ResponseWriter, r *http.Request) {
	svc, err := yuStorage()
	if err != nil {
		yuStorageFail(w, err)
		return
	}
	seg := strings.Split(strings.TrimPrefix(r.URL.Path, yuSharePrefix), "/")
	if len(seg) > 2 || !yuShareCodeRe.MatchString(seg[0]) {
		yuStorageFail(w, yuErrf(http.StatusNotFound, "分享不存在或已被撤销"))
		return
	}
	action := ""
	if len(seg) == 2 {
		action = seg[1]
	}
	ip := yuClientIP(r)
	client, err := yuRootClient(ip)
	if err != nil {
		yuStorageFail(w, err)
		return
	}
	h := &yuSharePublic{yuStorageSvc: svc, w: w, r: r, ip: ip, client: client, root: yuMinioS3{c: client}}
	if err := h.serve(seg[0], action); err != nil {
		yuStorageFail(w, err)
	}
}

func (h *yuSharePublic) serve(code, action string) error {
	s, ok, err := h.shares.Get(h.r.Context(), code)
	if err != nil {
		return err
	}
	if !ok {
		return yuErrf(http.StatusNotFound, "分享不存在或已被撤销")
	}
	if h.shares.expired(s) {
		return yuErrf(http.StatusGone, "分享已过期")
	}
	verified := s.Password == "" || h.cookieOK(s)
	m := h.r.Method
	switch {
	case action == "" && m == http.MethodGet:
		return h.view(s, verified)
	case action == "verify" && m == http.MethodPost:
		return h.verify(s)
	case action == "download" && (m == http.MethodGet || m == http.MethodHead), action == "zip" && m == http.MethodGet:
		if !verified {
			return yuErrf(http.StatusForbidden, "请先输入提取码")
		}
		if action == "zip" {
			return h.zip(s)
		}
		return h.download(s)
	}
	return yuErrf(http.StatusNotFound, "接口不存在")
}

func (h *yuSharePublic) cookieOK(s yuShare) bool {
	c, err := h.r.Cookie("yu_share_" + s.Code)
	return err == nil && yuShareTokenOK(yuShareSecret(), s, c.Value)
}

func (h *yuSharePublic) verify(s yuShare) error {
	key := h.ip + "|" + s.Code
	if !h.limiter.Allow(key) {
		return yuErrf(http.StatusTooManyRequests, "提取码错误次数过多，请 10 分钟后再试")
	}
	var req struct {
		Password string `json:"password"`
	}
	c := &yuStorageReq{w: h.w, r: h.r}
	if err := c.decode(&req); err != nil {
		return err
	}
	if !yuSharePasswordOK(s, req.Password) {
		h.limiter.Fail(key)
		return yuErrf(http.StatusForbidden, "提取码不正确")
	}
	h.limiter.Reset(key)
	cookie := &http.Cookie{
		Name:     "yu_share_" + s.Code,
		Value:    yuShareToken(yuShareSecret(), s),
		Path:     yuSharePrefix + s.Code,
		HttpOnly: true,
		Secure:   h.r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   yuShareCookieDays * 24 * 3600,
	}
	if s.ExpiresAt != nil {
		cookie.MaxAge = max(int(time.Until(*s.ExpiresAt).Seconds()), 1)
	}
	http.SetCookie(h.w, cookie)
	yuJSON(h.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

func (h *yuSharePublic) view(s yuShare, verified bool) error {
	page := yuSharePage{Code: s.Code, Title: s.Title, Count: len(s.Items), ExpiresAt: s.ExpiresAt, NeedsPassword: !verified}
	if !verified {
		yuJSON(h.w, http.StatusOK, page)
		return nil
	}
	ctx := h.r.Context()
	prefix := h.r.URL.Query().Get("prefix")
	items := s.Items
	if prefix == "" && len(items) == 1 && !strings.HasSuffix(items[0], "/") {
		st, err := h.root.Stat(ctx, s.Bucket, items[0])
		if err != nil {
			if yuIsNotFound(err) {
				return yuErrf(http.StatusNotFound, "文件已被删除或移动")
			}
			return err
		}
		size := st.Size
		page.SingleFile = true
		page.Crumbs = []yuShareCrumb{}
		page.Rows = []yuShareRow{{Key: items[0], Name: yuBaseName(items[0]), Size: &size, LastModified: yuTimePtr(st.LastModified)}}
		yuJSON(h.w, http.StatusOK, page)
		return nil
	}
	single := ""
	if len(items) == 1 && strings.HasSuffix(items[0], "/") {
		single = items[0]
	}
	if prefix == "" {
		prefix = single
	}
	if prefix != "" {
		if err := yuCheckPrefix(prefix); err != nil {
			return err
		}
		if yuShareFolderRoot(s, prefix) == "" {
			return yuErrf(http.StatusForbidden, "无权访问这个目录")
		}
	}
	rows, err := h.rows(ctx, s, prefix)
	if err != nil {
		return err
	}
	page.Prefix, page.Rows, page.Crumbs = prefix, rows, yuShareCrumbs(s, prefix, single != "")
	yuJSON(h.w, http.StatusOK, page)
	return nil
}

func (h *yuSharePublic) rows(ctx context.Context, s yuShare, prefix string) ([]yuShareRow, error) {
	rows := []yuShareRow{}
	if prefix == "" {
		for _, key := range s.Items {
			if strings.HasSuffix(key, "/") {
				rows = append(rows, yuShareRow{Key: key, Name: yuBaseName(key), Folder: true})
				continue
			}
			st, err := h.root.Stat(ctx, s.Bucket, key)
			if err != nil {
				continue
			}
			size := st.Size
			rows = append(rows, yuShareRow{Key: key, Name: yuBaseName(key), Size: &size, LastModified: yuTimePtr(st.LastModified)})
		}
		return rows, nil
	}
	files, folders, err := yuListDir(ctx, h.root, s.Bucket, prefix)
	if err != nil {
		return nil, err
	}
	for _, f := range folders {
		rows = append(rows, yuShareRow{Key: f, Name: yuBaseName(f), Folder: true})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	for _, f := range files {
		size := f.Size
		rows = append(rows, yuShareRow{Key: f.Name, Name: yuBaseName(f.Name), Size: &size, LastModified: f.LastModified})
	}
	return rows, nil
}

// yuShareCrumbs 只分享了一个文件夹时从该文件夹开始，否则第一级是"全部文件"（name 为空，由前端显示）
func yuShareCrumbs(s yuShare, prefix string, singleFolder bool) []yuShareCrumb {
	crumbs := []yuShareCrumb{}
	if !singleFolder {
		crumbs = append(crumbs, yuShareCrumb{})
	}
	root := yuShareFolderRoot(s, prefix)
	if prefix == "" || root == "" {
		return crumbs
	}
	crumbs = append(crumbs, yuShareCrumb{Name: yuBaseName(root), Prefix: root})
	p := root
	for _, part := range strings.Split(strings.TrimSuffix(prefix[len(root):], "/"), "/") {
		if part != "" {
			p += part + "/"
			crumbs = append(crumbs, yuShareCrumb{Name: part, Prefix: p})
		}
	}
	return crumbs
}

func (h *yuSharePublic) recordDownload(s yuShare, paths []string) {
	h.shares.Touch(GlobalContext, s.Code)
	h.audit.Record(yuAuditEntry{Action: "share_download", IP: h.ip, Bucket: s.Bucket, Paths: paths, Detail: s.Code})
}

func (h *yuSharePublic) download(s yuShare) error {
	key := h.r.URL.Query().Get("path")
	if key == "" || strings.HasSuffix(key, "/") || !yuShareAllows(s, key) {
		return yuErrf(http.StatusForbidden, "无权下载这个文件")
	}
	if err := yuServeObject(h.w, h.r, h.client, s.Bucket, key, false); err != nil {
		return err
	}
	if yuFirstRange(h.r) {
		h.recordDownload(s, []string{key})
	}
	return nil
}

// zip prefix 为空时打包全部条目，否则打包该子目录（必须在被分享的文件夹内）
func (h *yuSharePublic) zip(s yuShare) error {
	prefix := h.r.URL.Query().Get("prefix")
	paths, base := s.Items, s.BasePrefix
	if prefix != "" {
		if err := yuCheckPrefix(prefix); err != nil {
			return err
		}
		if yuShareFolderRoot(s, prefix) == "" {
			return yuErrf(http.StatusForbidden, "无权下载这个目录")
		}
		paths, base = []string{prefix}, prefix
	}
	entries, err := yuZipPlan(h.r.Context(), h.root, s.Bucket, paths, base)
	if err != nil {
		return err
	}
	h.recordDownload(s, paths)
	yuServeZip(h.w, h.r, h.client, s.Bucket, yuZipName(s.Bucket, paths, time.Now()), entries)
	return nil
}

// ==================== 后台维护 ====================

var yuStorageStartOnce sync.Once

// yuStorageStart 对象层就绪后：每 5 秒把操作记录落盘，每小时清理过期回收站和超期操作记录
func yuStorageStart() {
	yuStorageStartOnce.Do(func() { go yuStorageLoop(GlobalContext) })
}

func yuStorageLoop(ctx context.Context) {
	for newObjectLayerFn() == nil {
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
	svc, err := yuStorage()
	if err != nil {
		internalLogIf(ctx, err)
		return
	}
	flush := time.NewTicker(5 * time.Second)
	defer flush.Stop()
	maintain := time.NewTimer(time.Minute)
	defer maintain.Stop()
	for {
		select {
		case <-ctx.Done():
			fctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = svc.audit.Flush(fctx)
			cancel()
			return
		case <-flush.C:
			internalLogOnceIf(ctx, svc.audit.Flush(ctx), "yu-audit-flush")
		case <-svc.audit.kick:
			internalLogOnceIf(ctx, svc.audit.Flush(ctx), "yu-audit-flush")
		case <-maintain.C:
			_, err := svc.trash.PurgeExpired(ctx)
			internalLogOnceIf(ctx, err, "yu-trash-purge")
			internalLogOnceIf(ctx, svc.audit.Prune(ctx, yuEnvDays("YU_AUDIT_RETENTION_DAYS", 90)), "yu-audit-prune")
			maintain.Reset(time.Hour)
		}
	}
}

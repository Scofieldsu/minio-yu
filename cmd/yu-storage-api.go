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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/minio/console/models"
	"github.com/minio/madmin-go/v3"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const (
	yuStoragePrefix = "/api/v1/yu/storage/"
	yuJSONLimit     = 4 << 20
)

var (
	yuBucketNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
	// "buckets" 与桶列表接口同名，建了也无法在页面里打开
	yuReservedBuckets = []string{yuTrashBucket, "buckets"}
)

// yuStorageSvc 文件存储模块的进程级状态，首次使用时创建
type yuStorageSvc struct {
	jobs    *yuJobs
	audit   *yuAudit
	trash   *yuTrash
	shares  *yuShares
	zips    *yuZipTokens
	limiter *yuShareLimiter
	stats   *yuStats
}

var yuStorage = sync.OnceValues(func() (*yuStorageSvc, error) {
	root, err := yuRootClient("")
	if err != nil {
		return nil, err
	}
	meta := yuObjMeta{}
	rootS3 := yuMinioS3{c: root}
	return &yuStorageSvc{
		jobs:    newYuJobs(),
		audit:   newYuAudit(meta),
		trash:   newYuTrash(meta, rootS3),
		shares:  newYuShares(meta),
		zips:    newYuZipTokens(),
		limiter: newYuShareLimiter(),
		stats:   newYuStats(rootS3),
	}, nil
})

// yuClientIP 只有本机反向代理转发时才信任 X-Forwarded-For，否则外部可以伪造来源绕过提取码限流
func yuClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if first, _, _ := strings.Cut(r.Header.Get("X-Forwarded-For"), ","); strings.TrimSpace(first) != "" {
			return strings.TrimSpace(first)
		}
		if xr := strings.TrimSpace(r.Header.Get("X-Real-Ip")); xr != "" {
			return xr
		}
	}
	return host
}

func yuStorageFail(w http.ResponseWriter, err error) {
	status, msg, extra := yuErrResponse(err)
	if status >= http.StatusInternalServerError {
		internalLogIf(GlobalContext, err)
	}
	body := map[string]any{"error": msg, "code": http.StatusText(status)}
	for k, v := range extra {
		body[k] = v
	}
	yuJSON(w, status, body)
}

// ==================== 文件流 ====================

var (
	yuTextExts = map[string]bool{
		".txt": true, ".log": true, ".md": true, ".csv": true, ".ini": true, ".conf": true, ".cfg": true,
		".yaml": true, ".yml": true, ".toml": true, ".properties": true, ".py": true, ".ps1": true,
		".bat": true, ".cmd": true, ".sh": true, ".go": true, ".java": true, ".c": true, ".h": true,
		".cpp": true, ".sql": true, ".ts": true, ".tsx": true, ".jsx": true, ".vue": true, ".css": true,
	}
	// 能在浏览器里执行脚本的类型，预览时一律当纯文本
	yuScriptableExts = map[string]bool{".html": true, ".htm": true, ".xhtml": true, ".xml": true, ".js": true, ".mjs": true}
)

func yuContentType(name, stored string, inline bool) string {
	ext := strings.ToLower(path.Ext(name))
	switch {
	case inline && yuScriptableExts[ext], yuTextExts[ext]:
		return "text/plain; charset=utf-8"
	case ext == ".json":
		return "application/json; charset=utf-8"
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	if stored != "" && stored != "binary/octet-stream" {
		return stored
	}
	return "application/octet-stream"
}

// yuContentDisposition 同时给 ASCII 兜底名和 RFC 5987 编码的原名
func yuContentDisposition(kind, name string) string {
	ascii := strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)
	var enc strings.Builder
	for _, c := range []byte(name) {
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("!#$&+-.^_`|~", c) >= 0 {
			enc.WriteByte(c)
		} else {
			fmt.Fprintf(&enc, "%%%02X", c)
		}
	}
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, kind, ascii, enc.String())
}

// yuFirstRange 续传和视频拖动会发多次 Range 请求，只有从头开始的那次记操作记录
func yuFirstRange(r *http.Request) bool {
	rg := r.Header.Get("Range")
	return r.Method == http.MethodGet && (rg == "" || strings.HasPrefix(rg, "bytes=0-"))
}

// yuServeObject 返回错误时还没写响应；之后的传输错误由 ServeContent 自行处理
func yuServeObject(w http.ResponseWriter, r *http.Request, client *minio.Client, bucket, key string, inline bool) error {
	obj, err := client.GetObject(r.Context(), bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return err
	}
	defer obj.Close()
	st, err := obj.Stat()
	if err != nil {
		return err
	}
	name := yuBaseName(key)
	ctype := yuContentType(name, st.ContentType, inline)
	kind := "attachment"
	if inline {
		kind = "inline"
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Content-Disposition", yuContentDisposition(kind, name))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-cache")
	// 浏览器自带的 PDF 阅读器在 sandbox 下打不开
	if !strings.HasPrefix(ctype, "application/pdf") {
		h.Set("Content-Security-Policy", "sandbox")
	}
	if etag := strings.Trim(st.ETag, `"`); etag != "" {
		h.Set("ETag", `"`+etag+`"`)
	}
	http.ServeContent(w, r, "", st.LastModified, obj)
	return nil
}

func yuObjectGetter(ctx context.Context, client *minio.Client, bucket string) func(string) (io.ReadCloser, error) {
	return func(key string) (io.ReadCloser, error) {
		obj, err := client.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
		if err != nil {
			return nil, err
		}
		if _, err := obj.Stat(); err != nil {
			obj.Close()
			return nil, err
		}
		return obj, nil
	}
}

func yuServeZip(w http.ResponseWriter, r *http.Request, client *minio.Client, bucket, filename string, entries []yuZipEntry) {
	h := w.Header()
	h.Set("Content-Type", "application/zip")
	h.Set("Content-Disposition", yuContentDisposition("attachment", filename))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	_ = yuZipWrite(r.Context(), w, yuObjectGetter(r.Context(), client, bucket), entries)
}

// ==================== 已登录接口 ====================

type yuStorageReq struct {
	*yuStorageSvc
	w      http.ResponseWriter
	r      *http.Request
	mc     *madmin.AdminClient
	client *minio.Client
	user   yuS3
	who    string
	ip     string
	admin  *bool
}

// yuHandleStorage /api/v1/yu/storage/*；对象操作用登录用户自己的 STS 凭证，权限由 MinIO 判定
func yuHandleStorage(w http.ResponseWriter, r *http.Request, claims *models.Principal, mc *madmin.AdminClient) {
	svc, err := yuStorage()
	if err != nil {
		yuStorageFail(w, err)
		return
	}
	ip := yuClientIP(r)
	client, err := yuNewMinioClient(credentials.NewStaticV4(claims.STSAccessKeyID, claims.STSSecretAccessKey, claims.STSSessionToken), ip)
	if err != nil {
		yuStorageFail(w, err)
		return
	}
	c := &yuStorageReq{
		yuStorageSvc: svc, w: w, r: r, mc: mc, client: client,
		user: yuMinioS3{c: client}, who: claims.AccountAccessKey, ip: ip,
	}
	if err := c.route(strings.Split(strings.TrimPrefix(r.URL.Path, yuStoragePrefix), "/")); err != nil {
		yuStorageFail(w, err)
	}
}

func (c *yuStorageReq) route(seg []string) error {
	m, head, n := c.r.Method, seg[0], len(seg)
	switch {
	case head == "buckets" && n == 1 && m == http.MethodGet:
		return c.listBuckets()
	case head == "buckets" && n == 1 && m == http.MethodPost:
		return c.createBucket()
	case head == "buckets" && n == 2 && m == http.MethodDelete:
		return c.deleteBucket(seg[1])
	case head == "_zip" && n == 2 && m == http.MethodGet:
		return c.zipDownload(seg[1])
	case head == "_shares" && n == 1 && m == http.MethodGet:
		return c.listShares()
	case head == "_shares" && n == 2 && m == http.MethodDelete:
		return c.revokeShare(seg[1])
	case head == "_search" && n == 1 && m == http.MethodGet:
		return c.search()
	case head == "_stats" && n == 1 && m == http.MethodGet:
		return c.statsSnapshot()
	case head == "_jobs" && n == 2 && m == http.MethodGet:
		return c.jobStatus(seg[1])
	case head == "_trash" && n == 1 && m == http.MethodGet:
		return c.listTrash()
	case head == "_trash" && n == 1 && m == http.MethodDelete:
		return c.emptyTrash()
	case head == "_trash" && n == 3 && seg[2] == "restore" && m == http.MethodPost:
		return c.restoreTrash(seg[1])
	case head == "_trash" && n == 2 && m == http.MethodDelete:
		return c.purgeTrash(seg[1])
	case head == "_audit" && n == 1 && m == http.MethodGet:
		return c.queryAudit()
	case n == 2 && head != "" && head != "buckets" && !strings.HasPrefix(head, "_"):
		if head == yuTrashBucket {
			return yuErrf(http.StatusForbidden, "回收站不能直接访问，请使用回收站功能")
		}
		return c.bucketOp(head, seg[1])
	}
	return yuErrf(http.StatusNotFound, "接口不存在")
}

func (c *yuStorageReq) bucketOp(bucket, op string) error {
	m := c.r.Method
	switch {
	case op == "objects" && m == http.MethodGet:
		return c.listObjects(bucket)
	case op == "objects" && m == http.MethodDelete:
		return c.deleteObjects(bucket)
	case op == "upload" && m == http.MethodPut:
		return c.upload(bucket)
	case op == "download" && (m == http.MethodGet || m == http.MethodHead):
		return c.download(bucket)
	case op == "folder" && m == http.MethodPost:
		return c.createFolder(bucket)
	case op == "exists" && m == http.MethodPost:
		return c.exists(bucket)
	case op == "move" && m == http.MethodPost:
		return c.move(bucket)
	case op == "rename" && m == http.MethodPost:
		return c.rename(bucket)
	case op == "stat" && m == http.MethodGet:
		return c.stat(bucket)
	case op == "text" && m == http.MethodGet:
		return c.text(bucket)
	case op == "zip" && m == http.MethodPost:
		return c.zip(bucket)
	case op == "shares" && m == http.MethodPost:
		return c.createShare(bucket)
	}
	return yuErrf(http.StatusNotFound, "接口不存在")
}

func (c *yuStorageReq) ctx() context.Context { return c.r.Context() }

func (c *yuStorageReq) ok(v any) error {
	yuJSON(c.w, http.StatusOK, v)
	return nil
}

// decode 请求体为空时保留零值，由各接口自己校验必填项
func (c *yuStorageReq) decode(v any) error {
	err := json.NewDecoder(http.MaxBytesReader(c.w, c.r.Body, yuJSONLimit)).Decode(v)
	if err != nil && !errors.Is(err, io.EOF) {
		return yuErrf(http.StatusBadRequest, "请求内容不是合法的 JSON")
	}
	return nil
}

func (c *yuStorageReq) query(name string) string { return c.r.URL.Query().Get(name) }

func (c *yuStorageReq) isAdmin() bool {
	if c.admin == nil {
		admin := false
		if info, err := c.mc.AccountInfo(c.ctx(), madmin.AccountOpts{}); err == nil {
			admin = info.AccountName == globalActiveCred.AccessKey || yuPolicyIsAdmin(info.Policy)
		}
		c.admin = &admin
	}
	return *c.admin
}

func (c *yuStorageReq) record(action, bucket string, paths []string, count int, detail string) {
	c.audit.Record(yuAuditEntry{Action: action, User: c.who, IP: c.ip, Bucket: bucket, Paths: paths, Count: count, Detail: detail})
}

// runJob 后台执行；错误信息先转成给用户看的文案
func (c *yuStorageReq) runJob(kind string, fn func(ctx context.Context, p yuProgress) (any, error)) error {
	job := c.jobs.Run(kind, func(p yuProgress) (any, error) {
		res, err := fn(GlobalContext, p)
		if err != nil {
			_, msg, _ := yuErrResponse(err)
			return res, errors.New(msg)
		}
		return res, nil
	})
	return c.ok(map[string]any{"job": job})
}

func yuCheckPaths(paths []string) error {
	if len(paths) == 0 {
		return yuErrf(http.StatusBadRequest, "缺少参数 paths")
	}
	for _, p := range paths {
		if err := yuCheckObjectPath(p, true); err != nil {
			return err
		}
	}
	return nil
}

// ---------- 存储桶 ----------

func (c *yuStorageReq) visibleBuckets() ([]yuBucket, error) {
	all, err := c.user.ListBuckets(c.ctx())
	if err != nil {
		return nil, err
	}
	out := make([]yuBucket, 0, len(all))
	for _, b := range all {
		if b.Name != yuTrashBucket {
			out = append(out, b)
		}
	}
	return out, nil
}

func (c *yuStorageReq) listBuckets() error {
	buckets, err := c.visibleBuckets()
	if err != nil {
		return err
	}
	return c.ok(buckets)
}

func (c *yuStorageReq) createBucket() error {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	name := strings.TrimSpace(req.Name)
	if !yuBucketNameRe.MatchString(name) {
		return yuErrf(http.StatusBadRequest, "存储桶名称为 3-63 位小写字母、数字或连字符，且首尾不能是连字符")
	}
	for _, r := range yuReservedBuckets {
		if name == r {
			return yuErrf(http.StatusBadRequest, "「%s」是保留名称", name)
		}
	}
	if err := c.user.MakeBucket(c.ctx(), name); err != nil {
		return err
	}
	c.record("bucket_create", name, nil, 0, "")
	return c.ok(map[string]any{"ok": true, "bucket": name})
}

func (c *yuStorageReq) deleteBucket(name string) error {
	if name == yuTrashBucket {
		return yuErrf(http.StatusForbidden, "回收站不能删除")
	}
	if c.query("confirm") != name {
		return yuErrf(http.StatusBadRequest, "请输入存储桶名称确认删除")
	}
	ok, err := c.user.BucketExists(c.ctx(), name)
	if err != nil {
		return err
	}
	if !ok {
		return yuErrf(http.StatusNotFound, "存储桶不存在")
	}
	return c.runJob("bucket_delete", func(ctx context.Context, p yuProgress) (any, error) {
		n, err := c.trash.TrashBucket(ctx, c.user, name, c.who, p)
		if err != nil {
			return nil, err
		}
		c.stats.Forget(name)
		c.record("bucket_delete", name, nil, n, "")
		return map[string]any{"objects": n}, nil
	})
}

// ---------- 对象 ----------

func (c *yuStorageReq) listObjects(bucket string) error {
	prefix := c.query("prefix")
	if err := yuCheckPrefix(prefix); err != nil {
		return err
	}
	files, folders, err := yuListDir(c.ctx(), c.user, bucket, prefix)
	if err != nil {
		return err
	}
	if files == nil {
		files = []yuFileInfo{}
	}
	if folders == nil {
		folders = []string{}
	}
	return c.ok(map[string]any{"files": files, "folders": folders})
}

func (c *yuStorageReq) deleteObjects(bucket string) error {
	var req struct {
		Paths []string `json:"paths"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	if err := yuCheckPaths(req.Paths); err != nil {
		return err
	}
	return c.runJob("delete", func(ctx context.Context, p yuProgress) (any, error) {
		entries, objects, err := c.trash.TrashItems(ctx, c.user, bucket, req.Paths, c.who, p)
		if objects > 0 {
			c.record("delete", bucket, req.Paths, 0, "")
		}
		if err != nil {
			return nil, err
		}
		return map[string]any{"entries": entries, "objects": objects}, nil
	})
}

func (c *yuStorageReq) upload(bucket string) error {
	key := c.query("path")
	if err := yuCheckObjectPath(key, false); err != nil {
		return err
	}
	ctype := c.r.Header.Get("Content-Type")
	if ctype == "" || strings.HasPrefix(ctype, "application/x-www-form-urlencoded") {
		ctype = yuContentType(yuBaseName(key), "", false)
	}
	opts := minio.PutObjectOptions{ContentType: ctype, UserMetadata: map[string]string{"uploader": c.who}}
	if c.r.ContentLength < 0 {
		// 长度未知时 minio-go 默认按最大对象切片，会一次申请很大的缓冲
		opts.PartSize = 16 << 20
	}
	if _, err := c.client.PutObject(c.ctx(), bucket, key, c.r.Body, c.r.ContentLength, opts); err != nil {
		return err
	}
	c.record("upload", bucket, []string{key}, 0, "")
	return c.ok(map[string]any{"ok": true, "path": key})
}

func (c *yuStorageReq) download(bucket string) error {
	key := c.query("path")
	if err := yuCheckObjectPath(key, false); err != nil {
		return err
	}
	inline := c.query("inline") == "1"
	if err := yuServeObject(c.w, c.r, c.client, bucket, key, inline); err != nil {
		return err
	}
	if !inline && yuFirstRange(c.r) {
		c.record("download", bucket, []string{key}, 0, "")
	}
	return nil
}

func (c *yuStorageReq) createFolder(bucket string) error {
	var req struct {
		Name   string `json:"name"`
		Prefix string `json:"prefix"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	name, err := yuCheckName(req.Name)
	if err != nil {
		return err
	}
	if err := yuCheckPrefix(req.Prefix); err != nil {
		return err
	}
	key := req.Prefix + name + "/"
	exists, err := yuPrefixExists(c.ctx(), c.user, bucket, key)
	if err != nil {
		return err
	}
	if exists {
		return yuErrf(http.StatusConflict, "文件夹「%s」已存在", name)
	}
	if err := c.user.PutEmpty(c.ctx(), bucket, key); err != nil {
		return err
	}
	c.record("mkdir", bucket, []string{key}, 0, "")
	return c.ok(map[string]any{"ok": true, "path": key})
}

func (c *yuStorageReq) exists(bucket string) error {
	var req struct {
		Paths []string `json:"paths"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	if err := yuCheckPaths(req.Paths); err != nil {
		return err
	}
	existing, sugg, err := yuExistsWithSuggestions(c.ctx(), c.user, bucket, req.Paths)
	if err != nil {
		return err
	}
	if existing == nil {
		existing = []string{}
	}
	if sugg == nil {
		sugg = map[string]string{}
	}
	return c.ok(map[string]any{"existing": existing, "suggestions": sugg})
}

func (c *yuStorageReq) move(bucket string) error {
	var req struct {
		Items      []yuMoveItem `json:"items"`
		DestBucket string       `json:"dest_bucket"`
		Copy       bool         `json:"copy"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	dst := req.DestBucket
	if dst == "" {
		dst = bucket
	}
	if dst == yuTrashBucket {
		return yuErrf(http.StatusForbidden, "不能移动到回收站")
	}
	if len(req.Items) == 0 {
		return yuErrf(http.StatusBadRequest, "缺少参数 items")
	}
	plan, err := yuPlanMove(c.ctx(), c.user, bucket, req.Items, dst)
	if err != nil {
		return err
	}
	kind := "move"
	if req.Copy {
		kind = "copy"
	}
	srcs := make([]string, len(req.Items))
	for i, it := range req.Items {
		srcs[i] = it.Src
	}
	detail := "→ " + dst + "/" + yuParentPrefix(req.Items[0].Dst)
	return c.runJob(kind, func(ctx context.Context, p yuProgress) (any, error) {
		n, err := yuExecMove(ctx, c.user, bucket, dst, plan, req.Copy, p)
		if err != nil {
			return nil, err
		}
		c.record(kind, bucket, srcs, 0, detail)
		return map[string]any{"objects": n}, nil
	})
}

func (c *yuStorageReq) rename(bucket string) error {
	var req struct {
		Path    string `json:"path"`
		NewName string `json:"new_name"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	target, err := yuRenameTarget(req.Path, req.NewName)
	if err != nil {
		return err
	}
	plan, err := yuPlanMove(c.ctx(), c.user, bucket, []yuMoveItem{{Src: req.Path, Dst: target}}, bucket)
	if err != nil {
		return err
	}
	return c.runJob("rename", func(ctx context.Context, p yuProgress) (any, error) {
		n, err := yuExecMove(ctx, c.user, bucket, bucket, plan, false, p)
		if err != nil {
			return nil, err
		}
		c.record("rename", bucket, []string{req.Path}, 0, "→ "+target)
		return map[string]any{"objects": n}, nil
	})
}

func (c *yuStorageReq) stat(bucket string) error {
	key := c.query("path")
	if err := yuCheckObjectPath(key, false); err != nil {
		return err
	}
	st, err := c.user.Stat(c.ctx(), bucket, key)
	if err != nil {
		return err
	}
	etag := strings.Trim(st.ETag, `"`)
	var md5 any
	// 分片上传的 ETag 不是 MD5
	if etag != "" && !strings.Contains(etag, "-") {
		md5 = etag
	}
	uploader := st.Meta["uploader"]
	return c.ok(map[string]any{
		"name": key, "size": st.Size, "etag": etag, "md5": md5, "contentType": st.ContentType,
		"lastModified": yuTimePtr(st.LastModified), "uploader": uploader, "uploaderName": uploader,
	})
}

func (c *yuStorageReq) text(bucket string) error {
	key := c.query("path")
	if err := yuCheckObjectPath(key, false); err != nil {
		return err
	}
	st, err := c.user.Stat(c.ctx(), bucket, key)
	if err != nil {
		return err
	}
	var data []byte
	if n := min(st.Size, yuTextPreviewLimit); n > 0 {
		opts := minio.GetObjectOptions{}
		if err := opts.SetRange(0, n-1); err != nil {
			return err
		}
		obj, err := c.client.GetObject(c.ctx(), bucket, key, opts)
		if err != nil {
			return err
		}
		data, err = io.ReadAll(obj)
		obj.Close()
		if err != nil {
			return err
		}
	}
	truncated := st.Size > yuTextPreviewLimit
	text, encoding, binary := yuDecodeText(data, truncated)
	if binary {
		return c.ok(map[string]any{"binary": true, "size": st.Size})
	}
	return c.ok(map[string]any{"binary": false, "size": st.Size, "text": text, "encoding": encoding, "truncated": truncated})
}

// ---------- 打包下载 ----------

func (c *yuStorageReq) zip(bucket string) error {
	var req struct {
		Paths  []string `json:"paths"`
		Prefix string   `json:"prefix"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	if err := yuCheckPaths(req.Paths); err != nil {
		return err
	}
	entries, err := yuZipPlan(c.ctx(), c.user, bucket, req.Paths, req.Prefix)
	if err != nil {
		return err
	}
	var size int64
	for _, e := range entries {
		size += e.Size
	}
	filename := yuZipName(bucket, req.Paths, time.Now())
	token := c.zips.Create(c.who, bucket, entries, filename)
	c.record("zip", bucket, req.Paths, 0, "")
	return c.ok(map[string]any{"url": yuStoragePrefix + "_zip/" + token, "filename": filename, "count": len(entries), "size": size})
}

func (c *yuStorageReq) zipDownload(token string) error {
	t, ok := c.zips.Take(token, c.who)
	if !ok {
		return yuErrf(http.StatusNotFound, "下载地址已失效，请重新打包")
	}
	yuServeZip(c.w, c.r, c.client, t.Bucket, t.Filename, t.Entries)
	return nil
}

// ---------- 分享 ----------

type yuShareView struct {
	yuShare
	CreatedByName string `json:"created_by_name"`
	Expired       bool   `json:"expired"`
	URL           string `json:"url"`
}

func (c *yuStorageReq) shareView(s yuShare) yuShareView {
	return yuShareView{yuShare: s, CreatedByName: s.CreatedBy, Expired: c.shares.expired(s), URL: yuShareURL(c.r, s.Code)}
}

func (c *yuStorageReq) createShare(bucket string) error {
	var req struct {
		Paths    []string `json:"paths"`
		Prefix   string   `json:"prefix"`
		TTL      int      `json:"ttl"`
		Password string   `json:"password"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	rec, err := c.shares.Create(c.ctx(), c.user, bucket, req.Paths, req.Prefix, req.TTL, req.Password, c.who)
	if err != nil {
		return err
	}
	c.record("share_create", bucket, rec.Items, 0, rec.Code)
	return c.ok(c.shareView(rec))
}

func (c *yuStorageReq) listShares() error {
	all := c.query("mine") != "1" && c.isAdmin()
	recs, err := c.shares.List(c.ctx(), c.who, all)
	if err != nil {
		return err
	}
	items := make([]yuShareView, len(recs))
	for i, s := range recs {
		items[i] = c.shareView(s)
	}
	return c.ok(map[string]any{"items": items, "ttl_options": yuShareTTLs})
}

func (c *yuStorageReq) revokeShare(code string) error {
	rec, err := c.shares.Revoke(c.ctx(), code, c.who, c.isAdmin())
	if err != nil {
		return err
	}
	c.record("share_revoke", rec.Bucket, rec.Items, 0, rec.Code)
	return c.ok(map[string]any{"ok": true})
}

// ---------- 搜索 / 统计 / 任务 ----------

type yuSearchHit struct {
	Bucket       string     `json:"bucket"`
	Name         string     `json:"name"`
	IsFolder     bool       `json:"isFolder"`
	Size         *int64     `json:"size,omitempty"`
	LastModified *time.Time `json:"lastModified,omitempty"`
}

// search 文件名和路径中的文件夹名都参与匹配；没有列举权限的桶跳过
func (c *yuStorageReq) search() error {
	q := strings.ToLower(strings.TrimSpace(c.query("q")))
	if q == "" {
		return yuErrf(http.StatusBadRequest, "请输入搜索关键词")
	}
	var names []string
	if b := c.query("bucket"); b != "" {
		if b == yuTrashBucket {
			return yuErrf(http.StatusForbidden, "回收站不能直接访问，请使用回收站功能")
		}
		names = []string{b}
	} else {
		buckets, err := c.visibleBuckets()
		if err != nil {
			return err
		}
		for _, b := range buckets {
			names = append(names, b.Name)
		}
	}
	hits := []yuSearchHit{}
	seen := map[string]bool{}
	truncated := false
	for _, name := range names {
		err := c.user.Walk(c.ctx(), name, "", true, func(o yuObj) bool {
			isDir := strings.HasSuffix(o.Key, "/")
			parts := strings.Split(strings.TrimSuffix(o.Key, "/"), "/")
			dirs := parts
			if !isDir {
				dirs = parts[:len(parts)-1]
			}
			for i, part := range dirs {
				folder := strings.Join(parts[:i+1], "/") + "/"
				if strings.Contains(strings.ToLower(part), q) && !seen[name+"/"+folder] {
					seen[name+"/"+folder] = true
					hits = append(hits, yuSearchHit{Bucket: name, Name: folder, IsFolder: true})
				}
			}
			if !isDir && strings.Contains(strings.ToLower(parts[len(parts)-1]), q) {
				size := o.Size
				hits = append(hits, yuSearchHit{Bucket: name, Name: o.Key, Size: &size, LastModified: yuTimePtr(o.LastModified)})
			}
			if len(hits) >= yuSearchLimit {
				truncated = true
				return false
			}
			return true
		})
		if err != nil && !(len(names) > 1 && yuIsDenied(err)) {
			return err
		}
		if truncated {
			break
		}
	}
	if len(hits) > yuSearchLimit {
		hits = hits[:yuSearchLimit]
	}
	return c.ok(map[string]any{"results": hits, "truncated": truncated})
}

func (c *yuStorageReq) statsSnapshot() error {
	buckets, err := c.visibleBuckets()
	if err != nil {
		return err
	}
	names := make([]string, len(buckets))
	for i, b := range buckets {
		names[i] = b.Name
	}
	usage, updated, computing := c.stats.Snapshot(c.ctx(), names, c.query("refresh"))
	var total yuUsage
	for _, u := range usage {
		total.Size += u.Size
		total.Count += u.Count
	}
	trash, err := c.trash.Usage(c.ctx(), c.who, c.isAdmin())
	if err != nil {
		return err
	}
	return c.ok(yuStatsResult{
		Buckets: usage, Trash: trash, Total: total, Computing: computing,
		UpdatedAt: updated, RetentionDays: yuTrashRetentionDays(),
	})
}

func (c *yuStorageReq) jobStatus(id string) error {
	job, ok := c.jobs.Get(id)
	if !ok {
		return yuErrf(http.StatusNotFound, "任务不存在或已过期")
	}
	return c.ok(map[string]any{"job": job})
}

// ---------- 回收站 ----------

func (c *yuStorageReq) listTrash() error {
	items, err := c.trash.List(c.ctx(), c.who, c.isAdmin())
	if err != nil {
		return err
	}
	return c.ok(map[string]any{"items": items, "retention_days": yuTrashRetentionDays()})
}

func (c *yuStorageReq) emptyTrash() error {
	n, err := c.trash.Empty(c.ctx(), c.who, c.isAdmin())
	if err != nil {
		return err
	}
	if n > 0 {
		c.record("purge", "", nil, n, "")
	}
	return c.ok(map[string]any{"ok": true, "purged": n})
}

func (c *yuStorageReq) restoreTrash(id string) error {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := c.decode(&req); err != nil {
		return err
	}
	e, target, err := c.trash.PlanRestore(c.ctx(), id, req.Mode, c.who, c.isAdmin())
	if err != nil {
		return err
	}
	shown := target
	if shown == "" {
		shown = e.Name
	}
	return c.runJob("restore", func(ctx context.Context, p yuProgress) (any, error) {
		n, err := c.trash.Restore(ctx, e, target, p)
		if err != nil {
			return nil, err
		}
		c.stats.Forget(e.Bucket)
		c.record("restore", e.Bucket, []string{shown}, 0, "")
		return map[string]any{"objects": n, "path": target}, nil
	})
}

func (c *yuStorageReq) purgeTrash(id string) error {
	e, err := c.trash.Purge(c.ctx(), id, c.who, c.isAdmin())
	if err != nil {
		return err
	}
	shown := e.Path
	if shown == "" {
		shown = e.Name
	}
	c.record("purge", e.Bucket, []string{shown}, 0, "")
	return c.ok(map[string]any{"ok": true})
}

// ---------- 操作记录 ----------

func (c *yuStorageReq) queryAudit() error {
	limit, _ := strconv.Atoi(c.query("limit"))
	if limit <= 0 {
		limit = 200
	}
	limit = min(limit, 1000)
	f := yuAuditFilter{Bucket: c.query("bucket"), Action: c.query("action"), User: c.query("user"), Q: c.query("q"), Limit: limit}
	if !c.isAdmin() {
		f.Owner, f.User = c.who, ""
	}
	items, err := c.audit.Query(c.ctx(), f)
	if err != nil {
		return err
	}
	return c.ok(map[string]any{"items": items, "actions": yuAuditActions})
}

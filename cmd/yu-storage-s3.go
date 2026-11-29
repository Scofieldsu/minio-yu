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
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	consoleapi "github.com/minio/console/api"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	xnet "github.com/minio/pkg/v3/net"
)

type yuBucket struct {
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
}

type yuObj struct {
	Key          string
	Size         int64
	LastModified time.Time
	IsDir        bool
	ETag         string
	ContentType  string
	// Meta 用户元数据，key 小写且不带 x-amz-meta- 前缀
	Meta map[string]string
}

// yuS3 存储模块用到的对象操作；生产用 minio-go，测试用内存实现
type yuS3 interface {
	ListBuckets(ctx context.Context) ([]yuBucket, error)
	BucketExists(ctx context.Context, bucket string) (bool, error)
	MakeBucket(ctx context.Context, bucket string) error
	RemoveBucket(ctx context.Context, bucket string) error
	// Walk 逐个回调列举结果，fn 返回 false 停止；非递归时子目录以 IsDir 的公共前缀出现
	Walk(ctx context.Context, bucket, prefix string, recursive bool, fn func(yuObj) bool) error
	Stat(ctx context.Context, bucket, key string) (yuObj, error)
	// Copy 服务端复制；以 / 结尾的文件夹占位符直接新建空对象
	Copy(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string) error
	PutEmpty(ctx context.Context, bucket, key string) error
	// Remove 返回删除失败的 key 和第一个失败原因
	Remove(ctx context.Context, bucket string, keys []string) (failed []string, err error)
}

func yuList(ctx context.Context, s yuS3, bucket, prefix string, recursive bool) ([]yuObj, error) {
	var out []yuObj
	err := s.Walk(ctx, bucket, prefix, recursive, func(o yuObj) bool {
		out = append(out, o)
		return true
	})
	return out, err
}

func yuPrefixExists(ctx context.Context, s yuS3, bucket, prefix string) (bool, error) {
	found := false
	err := s.Walk(ctx, bucket, prefix, true, func(yuObj) bool {
		found = true
		return false
	})
	return found, err
}

// ==================== minio-go 实现 ====================

type yuMinioS3 struct{ c *minio.Client }

func (s yuMinioS3) ListBuckets(ctx context.Context) ([]yuBucket, error) {
	bs, err := s.c.ListBuckets(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]yuBucket, 0, len(bs))
	for _, b := range bs {
		out = append(out, yuBucket{Name: b.Name, Created: b.CreationDate})
	}
	return out, nil
}

func (s yuMinioS3) BucketExists(ctx context.Context, bucket string) (bool, error) {
	return s.c.BucketExists(ctx, bucket)
}

func (s yuMinioS3) MakeBucket(ctx context.Context, bucket string) error {
	return s.c.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
}

func (s yuMinioS3) RemoveBucket(ctx context.Context, bucket string) error {
	return s.c.RemoveBucket(ctx, bucket)
}

func (s yuMinioS3) Walk(ctx context.Context, bucket, prefix string, recursive bool, fn func(yuObj) bool) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	for o := range s.c.ListObjects(ctx, bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: recursive}) {
		if o.Err != nil {
			return o.Err
		}
		if !fn(yuObj{
			Key:          o.Key,
			Size:         o.Size,
			LastModified: o.LastModified,
			IsDir:        strings.HasSuffix(o.Key, "/"),
			ETag:         o.ETag,
		}) {
			return nil
		}
	}
	return nil
}

func (s yuMinioS3) Stat(ctx context.Context, bucket, key string) (yuObj, error) {
	oi, err := s.c.StatObject(ctx, bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return yuObj{}, err
	}
	meta := make(map[string]string, len(oi.UserMetadata))
	for k, v := range oi.UserMetadata {
		meta[strings.ToLower(k)] = v
	}
	return yuObj{
		Key:          oi.Key,
		Size:         oi.Size,
		LastModified: oi.LastModified,
		IsDir:        strings.HasSuffix(oi.Key, "/"),
		ETag:         oi.ETag,
		ContentType:  oi.ContentType,
		Meta:         meta,
	}, nil
}

func (s yuMinioS3) Copy(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string) error {
	if strings.HasSuffix(srcKey, "/") {
		return s.PutEmpty(ctx, dstBucket, dstKey)
	}
	// ComposeObject 在 5 GiB 以内走普通复制，超过时改用分片复制，两种都保留源元数据
	_, err := s.c.ComposeObject(ctx,
		minio.CopyDestOptions{Bucket: dstBucket, Object: dstKey},
		minio.CopySrcOptions{Bucket: srcBucket, Object: srcKey})
	return err
}

func (s yuMinioS3) PutEmpty(ctx context.Context, bucket, key string) error {
	_, err := s.c.PutObject(ctx, bucket, key, bytes.NewReader(nil), 0, minio.PutObjectOptions{})
	return err
}

func (s yuMinioS3) Remove(ctx context.Context, bucket string, keys []string) ([]string, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	ch := make(chan minio.ObjectInfo, len(keys))
	for _, k := range keys {
		ch <- minio.ObjectInfo{Key: k}
	}
	close(ch)
	var failed []string
	var firstErr error
	for e := range s.c.RemoveObjects(ctx, bucket, ch, minio.RemoveObjectsOptions{}) {
		failed = append(failed, e.ObjectName)
		if firstErr == nil {
			firstErr = e.Err
		}
	}
	return failed, firstErr
}

// ==================== 客户端 ====================

func yuS3Endpoint() (host string, secure bool, err error) {
	u, err := xnet.ParseHTTPURL(os.Getenv("CONSOLE_MINIO_SERVER"))
	if err != nil {
		return "", false, err
	}
	return u.Host, u.Scheme == "https", nil
}

func yuNewMinioClient(creds *credentials.Credentials, clientIP string) (*minio.Client, error) {
	host, secure, err := yuS3Endpoint()
	if err != nil {
		return nil, err
	}
	return minio.New(host, &minio.Options{
		Creds:     creds,
		Secure:    secure,
		Transport: consoleapi.PrepareSTSClientTransport(clientIP),
	})
}

// yuRootClient 进程内 root 凭证，只用于回收站与公开分享，调用前必须做范围校验
func yuRootClient(clientIP string) (*minio.Client, error) {
	cred := globalActiveCred
	return yuNewMinioClient(credentials.NewStaticV4(cred.AccessKey, cred.SecretKey, ""), clientIP)
}

// ==================== 错误 ====================

// yuStorageErr 业务错误，Status 为返回给前端的 HTTP 状态码，Extra 合并进错误响应体
type yuStorageErr struct {
	Status int
	Msg    string
	Extra  map[string]any
}

func (e *yuStorageErr) Error() string { return e.Msg }

func yuErrf(status int, format string, args ...any) *yuStorageErr {
	return &yuStorageErr{Status: status, Msg: fmt.Sprintf(format, args...)}
}

func yuS3Code(err error) string {
	var er minio.ErrorResponse
	if errors.As(err, &er) {
		return er.Code
	}
	return minio.ToErrorResponse(err).Code
}

func yuIsNotFound(err error) bool {
	var se *yuStorageErr
	if errors.As(err, &se) {
		return se.Status == http.StatusNotFound
	}
	switch yuS3Code(err) {
	case "NoSuchKey", "NoSuchObject", "NoSuchBucket", "NoSuchVersion":
		return true
	}
	return false
}

func yuIsDenied(err error) bool {
	var se *yuStorageErr
	if errors.As(err, &se) {
		return se.Status == http.StatusForbidden
	}
	return yuS3Code(err) == "AccessDenied"
}

var yuS3Messages = map[string]struct {
	status int
	msg    string
}{
	"NoSuchBucket":            {http.StatusNotFound, "存储桶不存在"},
	"NoSuchKey":               {http.StatusNotFound, "文件不存在"},
	"NoSuchObject":            {http.StatusNotFound, "文件不存在"},
	"AccessDenied":            {http.StatusForbidden, "没有权限执行这个操作"},
	"BucketAlreadyExists":     {http.StatusConflict, "存储桶已存在"},
	"BucketAlreadyOwnedByYou": {http.StatusConflict, "存储桶已存在"},
	"BucketNotEmpty":          {http.StatusConflict, "存储桶不为空"},
	"InvalidBucketName":       {http.StatusBadRequest, "存储桶名称不合法"},
	"XMinioInvalidObjectName": {http.StatusBadRequest, "文件名不合法"},
	"InvalidObjectName":       {http.StatusBadRequest, "文件名不合法"},
	"EntityTooLarge":          {http.StatusRequestEntityTooLarge, "文件太大"},
	"XMinioStorageFull":       {http.StatusInsufficientStorage, "磁盘空间不足"},
	"SlowDownWrite":           {http.StatusServiceUnavailable, "服务繁忙，请稍后再试"},
	"SlowDownRead":            {http.StatusServiceUnavailable, "服务繁忙，请稍后再试"},
}

// yuErrResponse 把错误转成 (状态码, 消息, 附加字段)
func yuErrResponse(err error) (int, string, map[string]any) {
	var se *yuStorageErr
	if errors.As(err, &se) {
		return se.Status, se.Msg, se.Extra
	}
	if errors.Is(err, context.Canceled) {
		return 499, "请求已取消", nil
	}
	if code := yuS3Code(err); code != "" {
		if m, ok := yuS3Messages[code]; ok {
			return m.status, m.msg, nil
		}
		er := minio.ToErrorResponse(err)
		if er.StatusCode >= 400 {
			return er.StatusCode, fmt.Sprintf("%s: %s", er.Code, er.Message), nil
		}
	}
	return http.StatusInternalServerError, err.Error(), nil
}

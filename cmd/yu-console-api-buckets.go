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
	"net"
	"net/http"
	"os"

	consoleapi "github.com/minio/console/api"
	"github.com/minio/console/models"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	xnet "github.com/minio/pkg/v3/net"
)

// newYuS3Client 使用 console 会话的 STS 凭证创建 S3 客户端
func newYuS3Client(r *http.Request, claims *models.Principal) (*minio.Client, error) {
	u, err := xnet.ParseHTTPURL(os.Getenv("CONSOLE_MINIO_SERVER"))
	if err != nil {
		return nil, err
	}
	clientIP, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		clientIP = r.RemoteAddr
	}
	return minio.New(u.Host, &minio.Options{
		Creds:     credentials.NewStaticV4(claims.STSAccessKeyID, claims.STSSecretAccessKey, claims.STSSessionToken),
		Secure:    u.Scheme == "https",
		Transport: consoleapi.PrepareSTSClientTransport(clientIP),
	})
}

// yuHandleBuckets DELETE /api/v1/yu/buckets/:name，桶必须为空
func yuHandleBuckets(w http.ResponseWriter, r *http.Request, claims *models.Principal) {
	name := yuName(r, "/api/v1/yu/buckets")
	if r.Method != http.MethodDelete {
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if name == "" {
		yuError(w, http.StatusBadRequest, "bucket name required")
		return
	}
	s3, err := newYuS3Client(r, claims)
	if err != nil {
		yuError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := s3.RemoveBucket(r.Context(), name); err != nil {
		yuError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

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
	"github.com/minio/madmin-go/v3"
	"github.com/minio/minio-go/v7/pkg/credentials"
	xnet "github.com/minio/pkg/v3/net"
)

// newYuAdminClient 使用 STS 凭证创建 madmin 客户端
// 复用 console 的 endpoint 配置和 TLS transport（信任 MinIO 自己的 CA）
func newYuAdminClient(r *http.Request, claims *models.Principal) (*madmin.AdminClient, error) {
	// console 的 getMinIOEndpoint() 未导出，这里按同样规则解析 CONSOLE_MINIO_SERVER
	u, err := xnet.ParseHTTPURL(os.Getenv("CONSOLE_MINIO_SERVER"))
	if err != nil {
		return nil, err
	}
	endpoint, secure := u.Host, u.Scheme == "https"

	// 使用 STS 凭证（从 console token cookie 解析出来的）
	creds := credentials.NewStaticV4(
		claims.STSAccessKeyID,
		claims.STSSecretAccessKey,
		claims.STSSessionToken,
	)

	mc, err := madmin.NewWithOptions(endpoint, &madmin.Options{
		Creds:  creds,
		Secure: secure,
	})
	if err != nil {
		return nil, err
	}

	clientIP, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		clientIP = r.RemoteAddr
	}
	mc.SetCustomTransport(consoleapi.PrepareSTSClientTransport(clientIP))
	mc.SetAppInfo("minio-yu-console", "1.0.0")
	return mc, nil
}

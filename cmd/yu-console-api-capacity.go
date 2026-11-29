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
	"net/http"

	"github.com/minio/madmin-go/v3"
)

// yuHandleCapacity GET /api/v1/yu/capacity: raw drive capacity summed over all drives.
func yuHandleCapacity(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	if r.Method != http.MethodGet {
		yuError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	info, err := mc.ServerInfo(r.Context())
	if err != nil {
		yuError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var total, used, avail uint64
	drives, online := 0, 0
	for _, srv := range info.Servers {
		for _, d := range srv.Disks {
			drives++
			if d.State == madmin.DriveStateOk {
				online++
			}
			total += d.TotalSpace
			used += d.UsedSpace
			avail += d.AvailableSpace
		}
	}
	yuJSON(w, http.StatusOK, map[string]interface{}{
		"total":        total,
		"used":         used,
		"available":    avail,
		"drives":       drives,
		"drivesOnline": online,
	})
}

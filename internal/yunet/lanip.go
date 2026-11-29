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

// Package yunet 提供 minio-yu 控制台与启动器共用的网络小工具。
package yunet

import "net"

// PrimaryLANIP 返回本机在局域网里的 IPv4（分享链接、启动器显示的局域网网址用），找不到时为空。
func PrimaryLANIP() string {
	var route net.IP
	// UDP "连接"不发包，只用来问系统默认路由走哪个地址
	if conn, err := net.Dial("udp", "8.8.8.8:80"); err == nil {
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
			route = addr.IP
		}
		conn.Close()
	}
	var candidates []net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok {
			candidates = append(candidates, ipn.IP)
		}
	}
	return PickLANIP(route, candidates)
}

// lanRank 越小越像真实局域网地址；0 表示不可用。
// 代理软件的 TUN 模式会占用默认路由并使用 198.18.0.0/15，Hyper-V / WSL 虚拟网卡多在 172.16.0.0/12
func lanRank(ip net.IP) int {
	ip4 := ip.To4()
	if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() || ip4.IsUnspecified() {
		return 0
	}
	switch {
	case ip4[0] == 192 && ip4[1] == 168:
		return 1
	case ip4[0] == 10:
		return 2
	case ip4[0] == 172 && ip4[1]&0xf0 == 16:
		return 3
	case ip4[0] == 198 && ip4[1]&0xfe == 18:
		return 0
	}
	return 4
}

// PickLANIP 默认路由地址是私网地址就用它，否则从网卡地址里挑最像局域网的
func PickLANIP(route net.IP, candidates []net.IP) string {
	if r := lanRank(route); r >= 1 && r <= 3 {
		return route.To4().String()
	}
	best, bestRank := "", 0
	for _, ip := range candidates {
		if r := lanRank(ip); r > 0 && (bestRank == 0 || r < bestRank) {
			best, bestRank = ip.To4().String(), r
		}
	}
	if best == "" && lanRank(route) > 0 {
		return route.To4().String()
	}
	return best
}

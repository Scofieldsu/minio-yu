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

package yunet

import (
	"net"
	"testing"
)

func TestPickLANIP(t *testing.T) {
	ips := func(ss ...string) []net.IP {
		var out []net.IP
		for _, s := range ss {
			out = append(out, net.ParseIP(s))
		}
		return out
	}
	cases := []struct {
		name  string
		route string
		cands []net.IP
		want  string
	}{
		{"private default route wins", "10.1.2.3", ips("192.168.1.5"), "10.1.2.3"},
		{"proxy TUN route skipped", "198.18.0.1", ips("198.18.0.1", "172.20.0.1", "192.168.1.5", "127.0.0.1"), "192.168.1.5"},
		{"10/8 before 172.16/12", "198.19.0.1", ips("172.31.0.9", "10.0.0.8", "fe80::1"), "10.0.0.8"},
		{"public route kept when nothing private", "203.0.113.7", ips("127.0.0.1", "169.254.1.1"), "203.0.113.7"},
		{"public interface address", "", ips("203.0.113.9"), "203.0.113.9"},
		{"nothing usable", "", ips("127.0.0.1", "198.18.0.1"), ""},
	}
	for _, c := range cases {
		if got := PickLANIP(net.ParseIP(c.route), c.cands); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

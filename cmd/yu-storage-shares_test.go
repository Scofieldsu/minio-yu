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
	"crypto/tls"
	"net"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestYuShares(now *time.Time) *yuShares {
	s := newYuShares(newYuMemMeta())
	s.now = func() time.Time { return *now }
	return s
}

func TestYuShareScope(t *testing.T) {
	s := yuShare{Items: []string{"docs/a.txt", "docs/reports/", "pics/"}}
	allowed := []string{"docs/a.txt", "docs/reports/", "docs/reports/q4.pdf", "docs/reports/2026/x.pdf", "pics/cat.png"}
	denied := []string{
		"docs/b.txt", "docs/", "docs/reports", "docs/reportsX/a", "docs/reports/../secret.txt",
		"docs/reports/./x", "docs/reports//x", "/docs/a.txt", "", "picsX/a",
	}
	for _, k := range allowed {
		if !yuShareAllows(s, k) {
			t.Errorf("%q should be allowed", k)
		}
	}
	for _, k := range denied {
		if yuShareAllows(s, k) {
			t.Errorf("%q should be denied", k)
		}
	}
	if got := yuShareFolderRoot(s, "docs/reports/2026/"); got != "docs/reports/" {
		t.Errorf("folder root = %q", got)
	}
	if got := yuShareFolderRoot(s, "docs/"); got != "" {
		t.Errorf("parent of a shared folder is out of scope, got %q", got)
	}
}

func TestYuSharesCreateListRevoke(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("docs", "a.txt", "reports/q4.pdf", "secret/x.txt")
	ss := newTestYuShares(&now)
	alice := w.as("read:docs/secret/")

	rec, err := ss.Create(ctx, alice, "docs", []string{"a.txt", "reports/", "a.txt"}, "", 86400, "Ab12", "alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Code) != 10 || len(rec.Items) != 2 || rec.Title != "a.txt" || rec.ExpiresAt == nil ||
		!rec.ExpiresAt.Equal(now.Add(24*time.Hour)) || rec.Password != "Ab12" || rec.CreatedBy != "alice" {
		t.Fatalf("unexpected record: %+v", rec)
	}
	forever, err := ss.Create(ctx, alice, "docs", []string{"reports/q4.pdf"}, "reports/", 0, "", "alice")
	if err != nil || forever.ExpiresAt != nil {
		t.Fatalf("forever share: %+v %v", forever, err)
	}

	bad := []struct {
		paths    []string
		ttl      int
		password string
		status   int
	}{
		{[]string{"a.txt"}, 123, "", 400},
		{[]string{"a.txt"}, 3600, "abc", 400},
		{[]string{"a.txt"}, 3600, "ab-12", 400},
		{[]string{"missing.txt"}, 3600, "", 404},
		{[]string{"nofolder/"}, 3600, "", 404},
		{[]string{"secret/x.txt"}, 3600, "", 403},
		{[]string{"../x"}, 3600, "", 400},
	}
	for _, c := range bad {
		if _, err := ss.Create(ctx, alice, "docs", c.paths, "", c.ttl, c.password, "alice"); yuStatusOf(err) != c.status && !(c.status == 403 && yuIsDenied(err)) {
			t.Errorf("%v ttl=%d pw=%q: got %v, want %d", c.paths, c.ttl, c.password, err, c.status)
		}
	}

	_, _ = ss.Create(ctx, w.root(), "docs", []string{"a.txt"}, "", 3600, "", "bob")
	mine, _ := ss.List(ctx, "alice", false)
	all, _ := ss.List(ctx, "alice", true)
	if len(mine) != 2 || len(all) != 3 {
		t.Fatalf("mine=%d all=%d", len(mine), len(all))
	}
	if _, err := ss.Revoke(ctx, rec.Code, "bob", false); yuStatusOf(err) != 403 {
		t.Fatalf("bob must not revoke alice's share: %v", err)
	}
	if _, err := ss.Revoke(ctx, rec.Code, "admin", true); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := ss.Get(ctx, rec.Code); ok {
		t.Fatal("revoked share must be gone")
	}
	if _, err := ss.Revoke(ctx, rec.Code, "admin", true); yuStatusOf(err) != 404 {
		t.Fatalf("second revoke should be 404: %v", err)
	}
}

func TestYuSharesExpiry(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	w := newYuFakeWorld()
	w.put("docs", "a.txt")
	ss := newTestYuShares(&now)
	rec, _ := ss.Create(ctx, w.root(), "docs", []string{"a.txt"}, "", 3600, "", "alice")
	if ss.expired(rec) {
		t.Fatal("fresh share should not be expired")
	}
	now = now.Add(2 * time.Hour)
	if !ss.expired(rec) {
		t.Fatal("share should expire after its ttl")
	}
	list, _ := ss.List(ctx, "alice", false)
	if len(list) != 1 {
		t.Fatalf("recently expired shares stay listed: %d", len(list))
	}
	now = now.Add(31 * 24 * time.Hour)
	if list, _ = ss.List(ctx, "alice", false); len(list) != 0 {
		t.Fatalf("shares expired for over 30 days are pruned: %d", len(list))
	}

	rec, _ = ss.Create(ctx, w.root(), "docs", []string{"a.txt"}, "", 3600, "", "alice")
	ss.Touch(ctx, rec.Code)
	got, _, _ := ss.Get(ctx, rec.Code)
	if got.Downloads != 1 || got.LastAccess == nil {
		t.Fatalf("touch: %+v", got)
	}
}

func TestYuShareTokenAndLimiter(t *testing.T) {
	secret := []byte("k")
	s := yuShare{Code: "abc", Password: "Ab12"}
	tok := yuShareToken(secret, s)
	if !yuShareTokenOK(secret, s, tok) || yuShareTokenOK(secret, s, tok+"x") || yuShareTokenOK([]byte("other"), s, tok) {
		t.Fatal("token must verify only with the same secret and share")
	}
	if !yuSharePasswordOK(s, " ab12 ") || yuSharePasswordOK(s, "ab13") {
		t.Fatal("password check is case-insensitive and trims spaces")
	}

	now := time.Now()
	l := newYuShareLimiter()
	l.now = func() time.Time { return now }
	for i := 0; i < 10; i++ {
		if !l.Allow("abc|1.2.3.4") {
			t.Fatalf("attempt %d should be allowed", i)
		}
		l.Fail("abc|1.2.3.4")
	}
	if l.Allow("abc|1.2.3.4") {
		t.Fatal("11th attempt within 10 minutes must be blocked")
	}
	if !l.Allow("abc|5.6.7.8") {
		t.Fatal("other IPs are not affected")
	}
	now = now.Add(11 * time.Minute)
	if !l.Allow("abc|1.2.3.4") {
		t.Fatal("block lifts after 10 minutes")
	}
}

func TestYuPickLANIP(t *testing.T) {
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
		if got := yuPickLANIP(net.ParseIP(c.route), c.cands); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestYuShareURL(t *testing.T) {
	lan := func() string { return "192.168.1.20" }
	cases := []struct {
		host, fwdProto, fwdHost string
		tls                     bool
		want                    string
	}{
		{"127.0.0.1:9201", "", "", false, "http://192.168.1.20:9201/s/abc"},
		{"localhost:9201", "", "", false, "http://192.168.1.20:9201/s/abc"},
		{"[::1]:9201", "", "", false, "http://192.168.1.20:9201/s/abc"},
		{"files.example.com", "", "", true, "https://files.example.com/s/abc"},
		{"10.0.0.5:9001", "https", "", false, "https://10.0.0.5:9001/s/abc"},
		{"127.0.0.1:9201", "", "nas.local:8080", false, "http://nas.local:8080/s/abc"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/api/v1/yu/storage/docs/shares", nil)
		r.Host = c.host
		if c.tls {
			r.TLS = &tls.ConnectionState{}
		}
		if c.fwdProto != "" {
			r.Header.Set("X-Forwarded-Proto", c.fwdProto)
		}
		if c.fwdHost != "" {
			r.Header.Set("X-Forwarded-Host", c.fwdHost)
		}
		if got := yuShareURLWith(r, "abc", lan); got != c.want {
			t.Errorf("host=%s: got %s, want %s", c.host, got, c.want)
		}
	}
}

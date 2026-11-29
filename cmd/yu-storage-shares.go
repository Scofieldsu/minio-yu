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
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"net"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	yuSharesIndex      = "shares.json"
	yuShareCodeLen     = 10
	yuShareCodeChars   = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	yuShareExpiredKeep = 30 * 24 * time.Hour
	yuShareFailWindow  = 10 * time.Minute
	yuShareMaxFails    = 10
)

// yuShareTTLs 有效期选项（秒），0 表示永久
var yuShareTTLs = []int{3600, 86400, 7 * 86400, 30 * 86400, 0}

var yuSharePasswordRe = regexp.MustCompile(`^[A-Za-z0-9]{4,8}$`)

// yuShare 分享记录；提取码明文保存（只返回给创建人和管理员），失败次数另行限流
type yuShare struct {
	Code       string     `json:"code"`
	Bucket     string     `json:"bucket"`
	Items      []string   `json:"items"`
	BasePrefix string     `json:"base_prefix"`
	Title      string     `json:"title"`
	CreatedBy  string     `json:"created_by"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	Password   string     `json:"password"`
	Downloads  int        `json:"downloads"`
	LastAccess *time.Time `json:"last_access"`
}

type yuShares struct {
	meta yuMeta
	now  func() time.Time
}

func newYuShares(meta yuMeta) *yuShares { return &yuShares{meta: meta, now: time.Now} }

func (ss *yuShares) expired(s yuShare) bool {
	return s.ExpiresAt != nil && !s.ExpiresAt.After(ss.now())
}

func yuShareCode() string {
	b := make([]byte, yuShareCodeLen)
	limit := big.NewInt(int64(len(yuShareCodeChars)))
	for i := range b {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			panic(err)
		}
		b[i] = yuShareCodeChars[n.Int64()]
	}
	return string(b)
}

// Create 用创建人自己的客户端确认每个条目存在且可读
func (ss *yuShares) Create(ctx context.Context, user yuS3, bucket string, paths []string, prefix string, ttl int, password, who string) (yuShare, error) {
	if !slices.Contains(yuShareTTLs, ttl) {
		return yuShare{}, yuErrf(http.StatusBadRequest, "有效期只能选 1 小时、1 天、7 天、30 天或永久")
	}
	password = strings.TrimSpace(password)
	if password != "" && !yuSharePasswordRe.MatchString(password) {
		return yuShare{}, yuErrf(http.StatusBadRequest, "提取码为 4-8 位字母或数字")
	}
	if err := yuCheckPrefix(prefix); err != nil {
		return yuShare{}, err
	}
	var items []string
	for _, p := range paths {
		if slices.Contains(items, p) {
			continue
		}
		if err := yuCheckObjectPath(p, true); err != nil {
			return yuShare{}, err
		}
		if strings.HasSuffix(p, "/") {
			ok, err := yuPrefixExists(ctx, user, bucket, p)
			if err != nil {
				return yuShare{}, err
			}
			if !ok {
				return yuShare{}, yuErrf(http.StatusNotFound, "文件夹「%s」不存在", yuBaseName(p))
			}
		} else if _, err := user.Stat(ctx, bucket, p); err != nil {
			if yuIsNotFound(err) {
				return yuShare{}, yuErrf(http.StatusNotFound, "文件「%s」不存在", yuBaseName(p))
			}
			return yuShare{}, err
		}
		items = append(items, p)
	}
	if len(items) == 0 {
		return yuShare{}, yuErrf(http.StatusBadRequest, "缺少参数 paths")
	}
	now := ss.now()
	rec := yuShare{
		Bucket:     bucket,
		Items:      items,
		BasePrefix: prefix,
		Title:      yuBaseName(items[0]),
		CreatedBy:  who,
		CreatedAt:  now,
		Password:   password,
	}
	if ttl > 0 {
		exp := now.Add(time.Duration(ttl) * time.Second)
		rec.ExpiresAt = &exp
	}
	err := yuMetaUpdateJSON(ctx, ss.meta, yuSharesIndex, func(m *map[string]yuShare) error {
		if *m == nil {
			*m = map[string]yuShare{}
		}
		for rec.Code == "" || (*m)[rec.Code].Code != "" {
			rec.Code = yuShareCode()
		}
		(*m)[rec.Code] = rec
		return nil
	})
	return rec, err
}

// List 新的在前；过期超过 30 天的顺手清掉
func (ss *yuShares) List(ctx context.Context, who string, all bool) ([]yuShare, error) {
	cutoff := ss.now().Add(-yuShareExpiredKeep)
	var recs map[string]yuShare
	err := yuMetaUpdateJSON(ctx, ss.meta, yuSharesIndex, func(m *map[string]yuShare) error {
		recs = *m
		stale := false
		for code, r := range *m {
			if r.ExpiresAt != nil && r.ExpiresAt.Before(cutoff) {
				delete(*m, code)
				stale = true
			}
		}
		if !stale {
			return errYuSkipWrite
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := []yuShare{}
	for _, r := range recs {
		if all || r.CreatedBy == who {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (ss *yuShares) Get(ctx context.Context, code string) (yuShare, bool, error) {
	m, err := yuMetaLoadJSON[map[string]yuShare](ctx, ss.meta, yuSharesIndex)
	if err != nil {
		return yuShare{}, false, err
	}
	r, ok := m[code]
	return r, ok, nil
}

func (ss *yuShares) Revoke(ctx context.Context, code, who string, admin bool) (yuShare, error) {
	var rec yuShare
	err := yuMetaUpdateJSON(ctx, ss.meta, yuSharesIndex, func(m *map[string]yuShare) error {
		r, ok := (*m)[code]
		if !ok {
			return yuErrf(http.StatusNotFound, "分享不存在或已撤销")
		}
		if !admin && r.CreatedBy != who {
			return yuErrf(http.StatusForbidden, "只能撤销自己创建的分享")
		}
		rec = r
		delete(*m, code)
		return nil
	})
	return rec, err
}

// Touch 记一次下载
func (ss *yuShares) Touch(ctx context.Context, code string) {
	now := ss.now()
	_ = yuMetaUpdateJSON(ctx, ss.meta, yuSharesIndex, func(m *map[string]yuShare) error {
		r, ok := (*m)[code]
		if !ok {
			return errYuSkipWrite
		}
		r.Downloads++
		r.LastAccess = &now
		(*m)[code] = r
		return nil
	})
}

// ==================== 范围 ====================

// yuShareFolderRoot prefix 落在哪个被分享的文件夹里，不在范围内返回空
func yuShareFolderRoot(s yuShare, prefix string) string {
	for _, it := range s.Items {
		if strings.HasSuffix(it, "/") && strings.HasPrefix(prefix, it) {
			return it
		}
	}
	return ""
}

// yuShareAllows key 是被分享的条目本身，或落在被分享的文件夹里；拒绝 .. 等越界写法
func yuShareAllows(s yuShare, key string) bool {
	if yuCheckObjectPath(key, true) != nil {
		return false
	}
	return slices.Contains(s.Items, key) || yuShareFolderRoot(s, key) != ""
}

// ==================== 提取码 ====================

func yuSharePasswordOK(s yuShare, input string) bool {
	return s.Password != "" && strings.EqualFold(strings.TrimSpace(input), s.Password)
}

// yuShareToken 验证通过后下发的 Cookie 值，绑定分享码和提取码
func yuShareToken(secret []byte, s yuShare) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("yu-share\x00" + s.Code + "\x00" + strings.ToLower(s.Password)))
	return hex.EncodeToString(mac.Sum(nil))
}

func yuShareTokenOK(secret []byte, s yuShare, token string) bool {
	return hmac.Equal([]byte(yuShareToken(secret, s)), []byte(token))
}

// yuShareLimiter 同一分享码 + IP 10 分钟内最多失败 10 次
type yuShareLimiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
	now   func() time.Time
}

func newYuShareLimiter() *yuShareLimiter {
	return &yuShareLimiter{fails: map[string][]time.Time{}, now: time.Now}
}

func (l *yuShareLimiter) recent(key string) []time.Time {
	cutoff := l.now().Add(-yuShareFailWindow)
	kept := l.fails[key][:0]
	for _, t := range l.fails[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.fails, key)
		return nil
	}
	l.fails[key] = kept
	return kept
}

func (l *yuShareLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(key)) < yuShareMaxFails
}

func (l *yuShareLimiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fails[key] = append(l.recent(key), l.now())
}

func (l *yuShareLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, key)
}

// ==================== 链接 ====================

// yuPrimaryLANIP 本机在局域网里的 IPv4，供分享链接使用
func yuPrimaryLANIP() string {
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
	return yuPickLANIP(route, candidates)
}

// yuLANRank 越小越像真实局域网地址；0 表示不可用。
// 代理软件的 TUN 模式会占用默认路由并使用 198.18.0.0/15，Hyper-V / WSL 虚拟网卡多在 172.16.0.0/12
func yuLANRank(ip net.IP) int {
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

// yuPickLANIP 默认路由地址是私网地址就用它，否则从网卡地址里挑最像局域网的
func yuPickLANIP(route net.IP, candidates []net.IP) string {
	if r := yuLANRank(route); r >= 1 && r <= 3 {
		return route.To4().String()
	}
	best, bestRank := "", 0
	for _, ip := range candidates {
		if r := yuLANRank(ip); r > 0 && (bestRank == 0 || r < bestRank) {
			best, bestRank = ip.To4().String(), r
		}
	}
	if best == "" && yuLANRank(route) > 0 {
		return route.To4().String()
	}
	return best
}

func yuShareURL(r *http.Request, code string) string {
	return yuShareURLWith(r, code, yuPrimaryLANIP)
}

// yuShareURLWith 分享链接；创建人用回环地址打开控制台时换成局域网 IP，别人才打得开
func yuShareURLWith(r *http.Request, code string, lanIP func() string) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if fh := r.Header.Get("X-Forwarded-Host"); fh != "" {
		host = strings.TrimSpace(strings.Split(fh, ",")[0])
	}
	name, port, err := net.SplitHostPort(host)
	if err != nil {
		name, port = strings.Trim(host, "[]"), ""
	}
	if name == "localhost" || net.ParseIP(name).IsLoopback() {
		if ip := lanIP(); ip != "" {
			name = ip
		}
	}
	if port != "" {
		host = net.JoinHostPort(name, port)
	} else if strings.Contains(name, ":") {
		host = "[" + name + "]"
	} else {
		host = name
	}
	return scheme + "://" + host + "/s/" + code
}

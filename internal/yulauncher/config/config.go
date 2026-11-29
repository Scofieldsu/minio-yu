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

// Package config 读写启动器的 config.env（与 MinIO 环境变量文件格式兼容）。
// Config 的方法都是并发安全的。
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// 配置键名
const (
	KeyRootUser     = "MINIO_ROOT_USER"
	KeyRootPassword = "MINIO_ROOT_PASSWORD"
	KeyAPIAddress   = "MINIO_ADDRESS"
	KeyVolumes      = "MINIO_VOLUMES"
	KeyWebAddress   = "YU_WEB_ADDRESS"
	KeyAutoRestart  = "YU_AUTO_RESTART"
	KeyOpenBrowser  = "YU_OPEN_BROWSER"
	KeyLogMaxMB     = "YU_LOG_MAX_MB"
	KeyTrashDays    = "YU_TRASH_RETENTION_DAYS"
	KeyAuditDays    = "YU_AUDIT_RETENTION_DAYS"

	// KeyConsoleAddress 已由启动器接管（子进程控制台只听回环随机端口），旧配置迁移时改为注释。
	KeyConsoleAddress = "MINIO_CONSOLE_ADDRESS"
	keyManagerAddress = "YU_MANAGER_ADDRESS"
)

// Defaults 是未显式设置时的取值。管理员账号没有默认值，由初始化向导填写。
var Defaults = map[string]string{
	KeyAPIAddress:  "0.0.0.0:9000",
	KeyWebAddress:  "0.0.0.0:9001",
	KeyVolumes:     "./data",
	KeyAutoRestart: "true",
	KeyOpenBrowser: "true",
	KeyLogMaxMB:    "50",
	KeyTrashDays:   "7",
	KeyAuditDays:   "90",
}

// childPassthrough 是 YU_ 前缀中需要透传给 minio 子进程的键。
var childPassthrough = map[string]bool{KeyTrashDays: true, KeyAuditDays: true}

const maskedPassword = "******"

// Config 是 config.env 的内存表示；保存时保留原有注释和行顺序。
type Config struct {
	Path    string
	BaseDir string

	mu    sync.RWMutex
	lines []string
	env   map[string]string
}

// Load 读取配置文件。文件不存在时返回的错误满足 os.IsNotExist。
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &Config{Path: path, BaseDir: filepath.Dir(path)}
	c.parse(string(data))
	return c, nil
}

func (c *Config) parse(text string) {
	text = strings.TrimPrefix(text, "\ufeff") // 记事本保存的 UTF-8 BOM
	text = strings.ReplaceAll(text, "\r\n", "\n")
	c.lines = strings.Split(strings.TrimRight(text, "\n"), "\n")
	c.env = map[string]string{}
	for _, line := range c.lines {
		if k, v, ok := parseLine(line); ok {
			c.env[k] = v
		}
	}
}

// parseLine 与 MinIO cmd/common-main.go 中 parsEnvEntry 的规则保持一致。
func parseLine(line string) (key, val string, ok bool) {
	s := strings.TrimSpace(line)
	if s == "" || strings.HasPrefix(s, "#") {
		return "", "", false
	}
	s = strings.TrimSpace(strings.TrimPrefix(s, "export "))
	key, val, found := strings.Cut(s, "=")
	if !found {
		return "", "", false
	}
	key, val = strings.TrimSpace(key), strings.TrimSpace(val)
	if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[len(val)-1] == val[0] {
		val = val[1 : len(val)-1]
	}
	return key, val, key != ""
}

// Get 返回配置值，未设置时回落到默认值。
func (c *Config) Get(key string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.getLocked(key)
}

func (c *Config) getLocked(key string) string {
	if v := c.env[key]; v != "" {
		return v
	}
	return Defaults[key]
}

// GetBool 解析布尔配置，无法解析时为 false。
func (c *Config) GetBool(key string) bool {
	b, _ := parseBool(c.Get(key))
	return b
}

// GetInt 解析整数配置，无法解析时回落到默认值。
func (c *Config) GetInt(key string) int {
	if n, err := strconv.Atoi(c.Get(key)); err == nil {
		return n
	}
	n, _ := strconv.Atoi(Defaults[key])
	return n
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off", "":
		return false, nil
	}
	return false, fmt.Errorf("无法识别的开关值 %q", s)
}

// Set 修改内存中的值，调用 Save 才落盘。空值表示删除该键。
func (c *Config) Set(key, val string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.env[key] = val
}

// Update 校验后批量更新并保存；校验或写盘失败时内存与文件都保持原样。
func (c *Config) Update(updates map[string]string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	old := c.applyLocked(updates)
	if err := c.validateLocked(); err != nil {
		c.restoreLocked(old)
		return err
	}
	if err := c.saveLocked(); err != nil {
		c.restoreLocked(old)
		return err
	}
	return nil
}

// Preview 返回应用 updates 后将写入的文件内容（密码已屏蔽），不修改配置。
func (c *Config) Preview(updates map[string]string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	old := c.applyLocked(updates)
	defer c.restoreLocked(old)
	if err := c.validateLocked(); err != nil {
		return "", err
	}
	lines := c.renderLocked()
	return joinLines(maskLines(lines)), nil
}

// Changed 返回 updates 中会改变实际取值的键（已排序）。
func (c *Config) Changed(updates map[string]string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var keys []string
	for k, v := range updates {
		if c.getLocked(k) != v {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

func (c *Config) applyLocked(updates map[string]string) map[string]*string {
	old := make(map[string]*string, len(updates))
	for k, v := range updates {
		if prev, ok := c.env[k]; ok {
			old[k] = &prev
		} else {
			old[k] = nil
		}
		c.env[k] = v
	}
	return old
}

func (c *Config) restoreLocked(old map[string]*string) {
	for k, v := range old {
		if v == nil {
			delete(c.env, k)
		} else {
			c.env[k] = *v
		}
	}
}

// Save 把内存中的值写回文件，保留注释与空行，unix 权限 0600。
func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saveLocked()
}

func (c *Config) saveLocked() error {
	out := c.renderLocked()
	if err := writeFileAtomic(c.Path, []byte(joinLines(out))); err != nil {
		return err
	}
	c.lines = out
	return nil
}

// renderLocked 按原有行顺序生成新内容：已有键原位替换，空值的键删除，新键按名称排序追加到末尾。
func (c *Config) renderLocked() []string {
	written := make(map[string]bool)
	var out []string
	for _, line := range c.lines {
		k, _, ok := parseLine(line)
		if !ok {
			out = append(out, line)
			continue
		}
		if v := c.env[k]; v != "" && !written[k] {
			written[k] = true
			out = append(out, formatLine(k, v))
		}
	}
	var keys []string
	for k, v := range c.env {
		if !written[k] && v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, formatLine(k, c.env[k]))
	}
	return out
}

func maskLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		if k, _, ok := parseLine(line); ok && k == KeyRootPassword {
			line = formatLine(k, maskedPassword)
		}
		out[i] = line
	}
	return out
}

func joinLines(lines []string) string {
	return strings.Join(lines, "\n") + "\n"
}

func formatLine(k, v string) string {
	if strings.ContainsAny(v, " \t") || strings.HasPrefix(v, "#") {
		if strings.Contains(v, `"`) && !strings.Contains(v, `'`) {
			return fmt.Sprintf("%s='%s'", k, v)
		}
		return fmt.Sprintf("%s=\"%s\"", k, v)
	}
	return fmt.Sprintf("%s=%s", k, v)
}

// Migrate 把旧版（双端口）配置迁移到唯一网址：YU_WEB_ADDRESS 取旧的 MINIO_CONSOLE_ADDRESS，
// 删除 YU_MANAGER_ADDRESS，MINIO_CONSOLE_ADDRESS 一行改为注释。有改动时返回 true，调用方负责 Save。
func (c *Config) Migrate() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	changed := false
	if _, ok := c.env[keyManagerAddress]; ok {
		delete(c.env, keyManagerAddress)
		changed = true
	}
	console, hasConsole := c.env[KeyConsoleAddress]
	if !hasConsole {
		return changed
	}
	delete(c.env, KeyConsoleAddress)
	addWeb := c.env[KeyWebAddress] == "" && console != ""
	var out []string
	for _, line := range c.lines {
		k, v, ok := parseLine(line)
		if !ok || k != KeyConsoleAddress {
			out = append(out, line)
			continue
		}
		out = append(out, fmt.Sprintf("# %s=%s  （已由启动器接管，网址改用 %s）", KeyConsoleAddress, v, KeyWebAddress))
		if addWeb {
			out = append(out, formatLine(KeyWebAddress, console))
			c.env[KeyWebAddress] = console
			addWeb = false
		}
	}
	c.lines = out
	return true
}

// ChildEnv 返回传给 minio 子进程的环境变量：过滤 YU_ 前缀（两个保留天数除外），
// 去掉由启动器接管的控制台地址；数据目录改由 ChildArgs 传递。
func (c *Config) ChildEnv() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	merged := map[string]string{}
	for k, v := range Defaults {
		merged[k] = v
	}
	for k, v := range c.env {
		if v != "" {
			merged[k] = v
		}
	}
	res := make([]string, 0, len(merged))
	for k, v := range merged {
		if strings.HasPrefix(k, "YU_") && !childPassthrough[k] {
			continue
		}
		if k == KeyConsoleAddress || k == KeyVolumes {
			continue
		}
		res = append(res, k+"="+v)
	}
	sort.Strings(res)
	return res
}

// ChildArgs 返回 minio 子进程的命令行参数。单个目录作为一个参数传递（路径可含空格）；
// 含 MinIO 省略号写法或 URL 时按空白拆成多个卷。
func (c *Config) ChildArgs() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v := strings.TrimSpace(c.getLocked(KeyVolumes))
	if strings.Contains(v, "{") || strings.Contains(v, "://") {
		return append([]string{"server"}, strings.Fields(v)...)
	}
	return []string{"server", c.resolvePath(v)}
}

func (c *Config) resolvePath(p string) string { return ResolveIn(c.BaseDir, p) }

// ResolveIn 把相对路径按 base 解析为绝对路径；绝对路径、URL 与省略号写法原样返回。
func ResolveIn(base, p string) string {
	if p == "" || strings.Contains(p, "://") || strings.Contains(p, "{") || filepath.IsAbs(p) {
		return p
	}
	abs, err := filepath.Abs(filepath.Join(base, p))
	if err != nil {
		return p
	}
	return abs
}

// ResolvePath 把相对路径按配置文件所在目录解析为绝对路径。
func (c *Config) ResolvePath(p string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.resolvePath(p)
}

// Raw 返回配置文件当前的完整文本（以内存为准，密码已屏蔽）。
func (c *Config) Raw() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return joinLines(maskLines(c.lines))
}

// Reload 从磁盘重新读取（用户可能手动编辑了文件）。
func (c *Config) Reload() error {
	data, err := os.ReadFile(c.Path)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.parse(string(data))
	return nil
}

// writeFileAtomic 先写临时文件再改名，避免写一半断电损坏配置。
func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

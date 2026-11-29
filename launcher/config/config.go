// Package config 读写 config.env（与 MinIO 的 MINIO_CONFIG_ENV_FILE 格式兼容）。
// Config 的方法都是并发安全的。
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// 配置键名
const (
	KeyRootUser       = "MINIO_ROOT_USER"
	KeyRootPassword   = "MINIO_ROOT_PASSWORD"
	KeyAPIAddress     = "MINIO_ADDRESS"
	KeyConsoleAddress = "MINIO_CONSOLE_ADDRESS"
	KeyVolumes        = "MINIO_VOLUMES"
	KeyRegion         = "MINIO_REGION_NAME"
	KeyBrowser        = "MINIO_BROWSER"
	KeyManagerAddress = "YU_MANAGER_ADDRESS"
	KeyAutoRestart    = "YU_AUTO_RESTART"
	KeyOpenBrowser    = "YU_OPEN_BROWSER"
	KeyLogMaxMB       = "YU_LOG_MAX_MB"
)

// Defaults：MinIO API、控制台、管理器默认都监听所有网卡（0.0.0.0）。
var Defaults = map[string]string{
	KeyRootUser:       "admin",
	KeyAPIAddress:     "0.0.0.0:9000",
	KeyConsoleAddress: "0.0.0.0:9001",
	KeyVolumes:        "./data",
	KeyBrowser:        "on",
	KeyManagerAddress: "0.0.0.0:9002",
	KeyAutoRestart:    "true",
	KeyOpenBrowser:    "true",
	KeyLogMaxMB:       "50",
}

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
	text = strings.TrimPrefix(text, "Feff") // 记事本保存的 UTF-8 BOM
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
	parts := strings.SplitN(s, "=", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	key, val = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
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

// GetBool 解析布尔配置。
func (c *Config) GetBool(key string) bool {
	switch strings.ToLower(c.Get(key)) {
	case "true", "1", "yes", "on":
		return true
	}
	return false
}

// All 返回所有显式设置的键值（拷贝）。
func (c *Config) All() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]string, len(c.env))
	for k, v := range c.env {
		out[k] = v
	}
	return out
}

// Set 修改内存中的值，调用 Save 才落盘。空值表示删除该键。
func (c *Config) Set(key, val string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.env[key] = val
}

// Update 验证后批量更新配置并保存。验证失败则回滚。
func (c *Config) Update(updates map[string]string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	old := make(map[string]string, len(updates))
	for k, v := range updates {
		old[k] = c.env[k]
		c.env[k] = v
	}
	if errs := c.validateLocked(); len(errs) > 0 {
		for k := range updates {
			c.env[k] = old[k]
		}
		return errs[0]
	}
	return c.saveLocked()
}

// Save 把 c.env 写回文件，保留注释与空行，unix 权限 0600。
func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saveLocked()
}

func (c *Config) saveLocked() error {
	updated := make(map[string]bool)
	var out []string
	for _, line := range c.lines {
		k, _, ok := parseLine(line)
		if !ok {
			out = append(out, line)
			continue
		}
		if v, exists := c.env[k]; exists && v != "" {
			updated[k] = true
			out = append(out, formatLine(k, v))
		}
	}
	var keys []string
	for k, v := range c.env {
		if !updated[k] && v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, formatLine(k, c.env[k]))
	}
	content := strings.Join(out, "\n") + "\n"
	if err := writeFileAtomic(c.Path, []byte(content)); err != nil {
		return err
	}
	c.lines = out
	return nil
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

// ToEnvSlice 转换为环境变量切片，过滤 YU_ 前缀，并解析相对路径。
func (c *Config) ToEnvSlice() []string {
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
		if strings.HasPrefix(k, "YU_") {
			continue
		}
		if k == KeyVolumes && v != "" {
			v = c.resolvePath(v)
		}
		res = append(res, fmt.Sprintf("%s=%s", k, v))
	}
	sort.Strings(res)
	return res
}

func (c *Config) resolvePath(p string) string {
	if strings.Contains(p, "://") || strings.Contains(p, "{") {
		return p
	}
	if filepath.IsAbs(p) {
		return p
	}
	abs, _ := filepath.Abs(filepath.Join(c.BaseDir, p))
	return abs
}

// ResolvePath 公开解析单个路径（用于日志目录等）。
func (c *Config) ResolvePath(relPath string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.resolvePath(relPath)
}

// Raw 返回配置文件当前的完整文本（以内存为准）。
func (c *Config) Raw() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return strings.Join(c.lines, "\n") + "\n"
}

// ReplaceRaw 用整段文本替换配置：解析、验证，通过后写盘；失败不改变当前配置。
func (c *Config) ReplaceRaw(text string) error {
	tmp := &Config{Path: c.Path, BaseDir: c.BaseDir}
	tmp.parse(text)
	if errs := tmp.validateLocked(); len(errs) > 0 {
		return errs[0]
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := writeFileAtomic(c.Path, []byte(strings.Join(tmp.lines, "\n")+"\n")); err != nil {
		return err
	}
	c.lines, c.env = tmp.lines, tmp.env
	return nil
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


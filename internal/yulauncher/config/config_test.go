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

package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func writeCfg(t *testing.T, text string) *Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.env")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const validBase = "MINIO_ROOT_USER=admin\nMINIO_ROOT_PASSWORD=secret123\n"

func TestLoadStripsBOMAndCRLF(t *testing.T) {
	c := writeCfg(t, "\ufeffMINIO_ROOT_USER=admin\r\nMINIO_ROOT_PASSWORD=secret123\r\n")
	if got := c.Get(KeyRootUser); got != "admin" {
		t.Fatalf("user = %q", got)
	}
	if got := c.Get(KeyRootPassword); got != "secret123" {
		t.Fatalf("password = %q", got)
	}
}

func TestMigrateLegacyConfig(t *testing.T) {
	c := writeCfg(t, `# 头部注释
MINIO_ROOT_USER=admin
MINIO_ROOT_PASSWORD=secret123
MINIO_ADDRESS=0.0.0.0:9000
MINIO_CONSOLE_ADDRESS=0.0.0.0:9001
MINIO_VOLUMES=./data

# === Web 管理器（配置界面）===
YU_MANAGER_ADDRESS=0.0.0.0:9002
# YU_AUTO_RESTART=false
`)
	if !c.Migrate() {
		t.Fatal("Migrate() = false, want true")
	}
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	text := readFile(t, c.Path)
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if lines[0] != "# 头部注释" {
		t.Fatalf("first line = %q", lines[0])
	}
	if strings.Contains(text, "YU_MANAGER_ADDRESS") {
		t.Fatalf("manager address not removed:\n%s", text)
	}
	if !strings.Contains(text, "\n# YU_AUTO_RESTART=false\n") {
		t.Fatalf("unrelated comment lost:\n%s", text)
	}
	for _, l := range lines {
		if strings.HasPrefix(l, "MINIO_CONSOLE_ADDRESS") {
			t.Fatalf("console address still active: %q", l)
		}
	}
	if !strings.Contains(text, "# MINIO_CONSOLE_ADDRESS=0.0.0.0:9001") {
		t.Fatalf("console address not commented:\n%s", text)
	}
	i := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "# MINIO_CONSOLE_ADDRESS") })
	if i < 0 || i+1 >= len(lines) || lines[i+1] != "YU_WEB_ADDRESS=0.0.0.0:9001" {
		t.Fatalf("YU_WEB_ADDRESS should follow the commented console line:\n%s", text)
	}

	c2, err := Load(c.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := c2.Get(KeyWebAddress); got != "0.0.0.0:9001" {
		t.Fatalf("web address = %q", got)
	}
	if got := c2.Get(KeyConsoleAddress); got != "" {
		t.Fatalf("console address = %q", got)
	}
	if c2.Migrate() {
		t.Fatal("second Migrate() = true, want false")
	}
}

func TestMigrateKeepsExistingWebAddress(t *testing.T) {
	c := writeCfg(t, validBase+"YU_WEB_ADDRESS=127.0.0.1:9100\nMINIO_CONSOLE_ADDRESS=0.0.0.0:9001\n")
	if !c.Migrate() {
		t.Fatal("Migrate() = false")
	}
	if got := c.Get(KeyWebAddress); got != "127.0.0.1:9100" {
		t.Fatalf("web address = %q", got)
	}
	if got := c.Get(KeyConsoleAddress); got != "" {
		t.Fatalf("console address = %q", got)
	}
}

func TestChildEnvAndArgs(t *testing.T) {
	c := writeCfg(t, validBase+`YU_WEB_ADDRESS=0.0.0.0:9001
YU_OPEN_BROWSER=false
YU_TRASH_RETENTION_DAYS=3
MINIO_CONSOLE_ADDRESS=0.0.0.0:9001
MINIO_REGION_NAME=cn-east-1
MINIO_VOLUMES=./data
`)
	env := c.ChildEnv()
	has := func(kv string) bool { return slices.Contains(env, kv) }
	for _, want := range []string{
		"MINIO_ROOT_USER=admin",
		"MINIO_ROOT_PASSWORD=secret123",
		"MINIO_REGION_NAME=cn-east-1",
		"MINIO_ADDRESS=0.0.0.0:9000",
		"YU_TRASH_RETENTION_DAYS=3",
		"YU_AUDIT_RETENTION_DAYS=90",
	} {
		if !has(want) {
			t.Errorf("ChildEnv missing %q: %v", want, env)
		}
	}
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case KeyWebAddress, KeyOpenBrowser, KeyConsoleAddress, KeyVolumes, KeyAutoRestart, KeyLogMaxMB:
			t.Errorf("ChildEnv should not contain %s", k)
		}
	}

	want := []string{"server", filepath.Join(c.BaseDir, "data")}
	if got := c.ChildArgs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("ChildArgs = %v, want %v", got, want)
	}

	spaced := filepath.Join(t.TempDir(), "my data")
	c.Set(KeyVolumes, spaced)
	if got := c.ChildArgs(); !reflect.DeepEqual(got, []string{"server", spaced}) {
		t.Fatalf("ChildArgs with spaces = %v", got)
	}
	c.Set(KeyVolumes, "/mnt/disk{1...4} /mnt/extra")
	if got := c.ChildArgs(); !reflect.DeepEqual(got, []string{"server", "/mnt/disk{1...4}", "/mnt/extra"}) {
		t.Fatalf("ChildArgs with ellipsis = %v", got)
	}
}

func TestFieldsRoundTrip(t *testing.T) {
	c := writeCfg(t, validBase+"YU_WEB_ADDRESS=0.0.0.0:9001\nMINIO_ADDRESS=0.0.0.0:9000\n")
	f := c.Fields()
	want := Fields{
		WebPort: 9001, S3Port: 9000, LAN: true, Volumes: "./data",
		AutoRestart: true, OpenBrowser: true, TrashDays: 7, AuditDays: 90, LogMaxMB: 50,
	}
	if f != want {
		t.Fatalf("Fields = %+v, want %+v", f, want)
	}

	f.LAN = false
	up := c.Updates(f)
	if up[KeyWebAddress] != "127.0.0.1:9001" || up[KeyAPIAddress] != "127.0.0.1:9000" {
		t.Fatalf("lan=false updates = %v", up)
	}
	if err := c.Update(up); err != nil {
		t.Fatal(err)
	}
	if c.Fields().LAN {
		t.Fatal("LAN should be false after update")
	}

	f = c.Fields()
	f.LAN = true
	up = c.Updates(f)
	if up[KeyWebAddress] != "0.0.0.0:9001" || up[KeyAPIAddress] != "0.0.0.0:9000" {
		t.Fatalf("lan=true updates = %v", up)
	}
}

func TestUpdatesKeepSpecificHost(t *testing.T) {
	c := writeCfg(t, validBase+"YU_WEB_ADDRESS=0.0.0.0:9001\nMINIO_ADDRESS=192.168.1.5:9000\n")
	f := c.Fields()
	f.S3Port = 9100
	up := c.Updates(f)
	if up[KeyAPIAddress] != "192.168.1.5:9100" {
		t.Fatalf("specific host lost: %v", up)
	}
	f.LAN = false
	if up = c.Updates(f); up[KeyAPIAddress] != "127.0.0.1:9100" {
		t.Fatalf("lan=false must bind loopback: %v", up)
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name, extra, key string
	}{
		{"same port", "YU_WEB_ADDRESS=0.0.0.0:9000\nMINIO_ADDRESS=0.0.0.0:9000\n", KeyWebAddress},
		{"port zero", "MINIO_ADDRESS=0.0.0.0:0\n", KeyAPIAddress},
		{"port too big", "YU_WEB_ADDRESS=0.0.0.0:70000\n", KeyWebAddress},
		{"bad address", "MINIO_ADDRESS=9000\n", KeyAPIAddress},
		{"trash days", "YU_TRASH_RETENTION_DAYS=0\n", KeyTrashDays},
		{"audit days", "YU_AUDIT_RETENTION_DAYS=abc\n", KeyAuditDays},
		{"log size", "YU_LOG_MAX_MB=0\n", KeyLogMaxMB},
		{"bool", "YU_AUTO_RESTART=maybe\n", KeyAutoRestart},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := writeCfg(t, validBase+tc.extra)
			err := c.Validate()
			var fe *FieldError
			if !errors.As(err, &fe) || fe.Key != tc.key {
				t.Fatalf("Validate() = %v, want FieldError for %s", err, tc.key)
			}
		})
	}

	creds := []struct {
		name, text, key string
	}{
		{"short user", "MINIO_ROOT_USER=ab\nMINIO_ROOT_PASSWORD=secret123\n", KeyRootUser},
		{"missing user", "MINIO_ROOT_PASSWORD=secret123\n", KeyRootUser},
		{"short password", "MINIO_ROOT_USER=admin\nMINIO_ROOT_PASSWORD=short\n", KeyRootPassword},
		{"long password", "MINIO_ROOT_USER=admin\nMINIO_ROOT_PASSWORD=" + strings.Repeat("x", 41) + "\n", KeyRootPassword},
		{"quote in password", "MINIO_ROOT_USER=admin\nMINIO_ROOT_PASSWORD=abc'defgh\n", KeyRootPassword},
	}
	for _, tc := range creds {
		t.Run(tc.name, func(t *testing.T) {
			c := writeCfg(t, tc.text)
			var fe *FieldError
			if err := c.Validate(); !errors.As(err, &fe) || fe.Key != tc.key {
				t.Fatalf("Validate() = %v, want FieldError for %s", err, tc.key)
			}
		})
	}

	if err := writeCfg(t, validBase).Validate(); err != nil {
		t.Fatalf("defaults should be valid: %v", err)
	}
}

func TestUpdateRollsBackOnInvalid(t *testing.T) {
	c := writeCfg(t, validBase+"MINIO_ADDRESS=0.0.0.0:9000\n")
	before := readFile(t, c.Path)
	err := c.Update(map[string]string{KeyAPIAddress: "0.0.0.0:9001", KeyWebAddress: "0.0.0.0:9001"})
	if err == nil {
		t.Fatal("Update() = nil, want error")
	}
	if got := c.Get(KeyAPIAddress); got != "0.0.0.0:9000" {
		t.Fatalf("in-memory value changed: %q", got)
	}
	if readFile(t, c.Path) != before {
		t.Fatal("file changed after failed update")
	}
}

func TestPreviewMasksPasswordAndDoesNotSave(t *testing.T) {
	c := writeCfg(t, "# 注释\n"+validBase+"MINIO_ADDRESS=0.0.0.0:9000\n")
	before := readFile(t, c.Path)
	text, err := c.Preview(map[string]string{KeyAPIAddress: "0.0.0.0:9100"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "MINIO_ADDRESS=0.0.0.0:9100") || !strings.HasPrefix(text, "# 注释\n") {
		t.Fatalf("preview missing change:\n%s", text)
	}
	if strings.Contains(text, "secret123") || !strings.Contains(text, "MINIO_ROOT_PASSWORD=******") {
		t.Fatalf("preview leaks password:\n%s", text)
	}
	if strings.Contains(c.Raw(), "secret123") {
		t.Fatal("Raw() leaks password")
	}
	if readFile(t, c.Path) != before || c.Get(KeyAPIAddress) != "0.0.0.0:9000" {
		t.Fatal("Preview must not change config")
	}
	if _, err := c.Preview(map[string]string{KeyAPIAddress: "bad"}); err == nil {
		t.Fatal("Preview of invalid config should fail")
	}
}

func TestChanged(t *testing.T) {
	c := writeCfg(t, validBase+"MINIO_ADDRESS=0.0.0.0:9000\n")
	got := c.Changed(map[string]string{
		KeyAPIAddress:  "0.0.0.0:9000",
		KeyWebAddress:  "0.0.0.0:9001", // 等于默认值
		KeyTrashDays:   "14",
		KeyOpenBrowser: "false",
	})
	if want := []string{KeyOpenBrowser, KeyTrashDays}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Changed = %v, want %v", got, want)
	}
}

func TestCreate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.env")
	in := Initial{
		User: "admin", Password: "secret123", Volumes: "./data",
		WebAddress: "0.0.0.0:9001", APIAddress: "0.0.0.0:9000",
	}
	if err := Create(path, in); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("created config invalid: %v", err)
	}
	for k, want := range map[string]string{
		KeyRootUser: "admin", KeyRootPassword: "secret123", KeyVolumes: "./data",
		KeyWebAddress: "0.0.0.0:9001", KeyAPIAddress: "0.0.0.0:9000",
	} {
		if got := c.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if c.Migrate() {
		t.Fatal("fresh config should not need migration")
	}
	if err := Create(path, in); err == nil {
		t.Fatal("Create over existing file should fail")
	}
}

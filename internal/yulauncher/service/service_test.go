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

package service

import (
	"reflect"
	"testing"
)

func TestServiceConfig(t *testing.T) {
	m := New(`C:\apps\minio-yu.exe`, `D:\data home`)
	cfg := m.config(true)
	if want := []string{"run", "--service", "--home", `D:\data home`}; !reflect.DeepEqual(cfg.Arguments, want) {
		t.Fatalf("Arguments = %q, want %q", cfg.Arguments, want)
	}
	if cfg.WorkingDirectory != `D:\data home` || cfg.Executable != `C:\apps\minio-yu.exe` || cfg.Name != DefaultName {
		t.Fatalf("config = %+v", cfg)
	}
	if got := cfg.Option["StartType"]; got != "automatic" {
		t.Fatalf("StartType = %v", got)
	}
	if got := m.config(false).Option["StartType"]; got != "manual" {
		t.Fatalf("StartType(manual) = %v", got)
	}
}

func TestElevatedCommandLine(t *testing.T) {
	got := commandLine([]string{"service", "enable", "--home", `D:\a b`, "--takeover", "42"})
	if want := `service enable --home "D:\a b" --takeover 42`; got != want {
		t.Fatalf("commandLine = %s, want %s", got, want)
	}
	for in, want := range map[string]string{
		``:          `""`,
		`D:\a b\`:   `"D:\a b\\"`,
		`say "hi"`:  `"say \"hi\""`,
		`a\"b c`:    `"a\\\"b c"`,
		`C:\plain\`: `C:\plain\`,
	} {
		if got := escapeArg(in); got != want {
			t.Errorf("escapeArg(%q) = %s, want %s", in, got, want)
		}
	}
}

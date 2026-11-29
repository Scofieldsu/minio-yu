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
	"encoding/json"
	"testing"

	"github.com/minio/madmin-go/v3"
	"github.com/minio/pkg/v3/policy"
)

func builtinPolicyJSON(t *testing.T, name string) []byte {
	t.Helper()
	for _, p := range policy.DefaultPolicies {
		if p.Name == name {
			b, err := json.Marshal(p.Definition)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
	}
	t.Fatalf("builtin policy %q not found", name)
	return nil
}

func TestYuPolicyIsAdmin(t *testing.T) {
	cases := []struct {
		name   string
		policy []byte
		want   bool
	}{
		{"consoleAdmin", builtinPolicyJSON(t, "consoleAdmin"), true},
		{"readwrite", builtinPolicyJSON(t, "readwrite"), false},
		{"readonly", builtinPolicyJSON(t, "readonly"), false},
		{"admin wildcard", []byte(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":["admin:*"]}]}`), true},
		{"explicit deny", []byte(`{"Version":"2012-10-17","Statement":[
			{"Effect":"Allow","Action":["admin:*"]},
			{"Effect":"Deny","Action":["admin:CreateUser"]}]}`), false},
		{"invalid json", []byte(`{not json`), false},
		{"empty", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := yuPolicyIsAdmin(c.policy); got != c.want {
				t.Fatalf("yuPolicyIsAdmin() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestYuWhoamiBucketsHidesTrash(t *testing.T) {
	got := yuWhoamiBuckets([]madmin.BucketAccessInfo{
		{Name: "docs", Size: 10, Objects: 2, Access: madmin.AccountAccess{Read: true, Write: true}},
		{Name: yuTrashBucket, Size: 99, Objects: 9, Access: madmin.AccountAccess{Read: true, Write: true}},
		{Name: "photos", Size: 5, Objects: 1, Access: madmin.AccountAccess{Read: true}},
	})
	want := []yuWhoamiBucket{
		{Name: "docs", Size: 10, Objects: 2, Read: true, Write: true},
		{Name: "photos", Size: 5, Objects: 1, Read: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("bucket %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

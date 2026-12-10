// Copyright 2026, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cmp_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestUnaryFilterValues(t *testing.T) {
	opt := cmp.FilterValues(func(v int) bool { return v < 0 }, cmp.Ignore())
	for _, tt := range []struct {
		name string
		x, y any
		want bool
	}{
		{"both match", []int{-1, 2}, []int{-9, 2}, true},
		{"one matches", []int{-1}, []int{9}, false},
		{"neither matches", []int{1}, []int{9}, false},
		{"missing value", []int{}, []int{-1}, false},
		{"different type", []string{"a"}, []string{"b"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := cmp.Equal(tt.x, tt.y, opt); got != tt.want {
				t.Errorf("cmp.Equal(%v, %v) = %t, want %t", tt.x, tt.y, got, tt.want)
			}
			if got := cmp.Equal(tt.y, tt.x, opt); got != tt.want {
				t.Errorf("cmp.Equal(%v, %v) = %t, want %t", tt.y, tt.x, got, tt.want)
			}
		})
	}
}

// Copyright 2026, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cmp

import (
	"strings"
	"testing"
)

func TestRecursiveReferenceDiffDistinguishesDistinctRootPointers(t *testing.T) {
	type node struct {
		parent *node
		child  *node
	}

	t2 := &node{}
	t1 := &node{child: t2}
	t2.parent = t1

	t3 := &node{child: t2}
	// t2 is shared intentionally. Both parent fields point to t3, so the
	// left root reaches t3 as a separate node while the right root is t3.
	t2.parent = t3

	diff := Diff(t1, t3, AllowUnexported(node{}))
	if !strings.Contains(diff, "⟪ref#0,ref#1⟫") {
		t.Fatalf("Diff does not distinguish the two root pointers:\n%s", diff)
	}
	if strings.Count(diff, "ref#0:") != 0 || strings.Count(diff, "ref#1:") != 2 {
		t.Fatalf("Diff does not preserve the shared pointer reference:\n%s", diff)
	}
}

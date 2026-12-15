// asmcheck

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package codegen

import "unsafe"

// From issue #77720: cmd/compile: field access on struct-returning method copies entire struct

type moveLoadBig struct {
	typ   int8
	index int64
	str   string
	pkgID string
}

type moveLoadHandle[T any] struct {
	value *T
}

func (h moveLoadHandle[T]) Value() T { return *h.value }

type moveLoadS struct {
	h moveLoadHandle[moveLoadBig]
}

func moveLoadFieldViaValue(s moveLoadS) int8 {
	// amd64:-`MOVUPS`
	// amd64:`MOVBLZX`
	return s.h.Value().typ
}

func moveLoadFieldViaValueInline(ss []moveLoadS, i int) int8 {
	// amd64:-`MOVUPS`
	// amd64:`MOVBLZX`
	return ss[i&7].h.Value().typ
}

// The destination of a copy is aligned like the type being copied, but the
// source pointer may be typed less strictly: it is only as aligned as its own
// type. Forwarding a load to such a source can turn an aligned load into a
// misaligned one, which targets that do not allow unaligned loads cannot
// execute. The load must stay on the copy in that case.

type moveLoadMisalignedB struct {
	x [16]byte
}

type moveLoadMisalignedS struct {
	pad, x uint64
}

func moveLoadMisaligned(p *moveLoadMisalignedB) uint64 {
	var s moveLoadMisalignedS
	// riscv64:-`MOV\s+8\(X[0-9]+\)`
	*(*moveLoadMisalignedB)(unsafe.Pointer(&s)) = *p
	// riscv64:`MOV\s+.*s\+16\(SP\), X[0-9]+`
	return s.x
}

// Same as above, for a load at offset zero, whose address does not contain
// an OffPtr.

type moveLoadMisalignedZeroS struct {
	x uint64
}

func moveLoadMisalignedZero(p *moveLoadMisalignedB) uint64 {
	var s moveLoadMisalignedZeroS
	// riscv64:-`MOV\s+\(X[0-9]+\)`
	*(*moveLoadMisalignedB)(unsafe.Pointer(&s)) = *p
	// riscv64:`MOV\s+.*s\+8\(SP\), X[0-9]+`
	return s.x
}

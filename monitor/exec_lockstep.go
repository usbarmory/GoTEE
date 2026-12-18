// Copyright (c) The GoTEE authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package monitor

import (
	"bytes"
	"errors"
)

// Clone returns a duplicate execution context suitable for lockstep operation
// (see Shadow field), the original Handler field is not carried over in the
// shadow copy.
func (ctx *ExecCtx) Clone() (shadow *ExecCtx) {
	s := *ctx
	s.Handler = nil
	s.Shadow = nil
	s.in = nil
	s.out = nil

	return &s
}

// lockstep runs a shadow execution context for a single scheduling cycle, an
// error is raised when the resulting state differs from the primary execution
// context.
func (shadow *ExecCtx) lockstep(primary *ExecCtx) (err error) {
	if err = shadow.Schedule(); err != nil {
		return
	}

	if shadow.Handler != nil {
		if err = shadow.Handler(primary); err != nil {
			return
		}
	}

	if !Equal(primary, shadow) {
		return errors.New("lockstep failure")
	}

	return
}

// sync propagates to the shadow execution context any register change applied
// to the primary one after lockstep(), (e.g. by its Handler).
//
// As both contexts are verified to be Equal() before the primary Handler is
// invoked, any difference at this point is introduced exclusively by the
// monitor and must be mirrored, regardless of how the Handler applied it.
func (shadow *ExecCtx) sync(primary *ExecCtx) {
	s := *primary

	// preserve shadow specific fields
	s.MMU = shadow.MMU
	s.Handler = shadow.Handler
	s.Shadow = nil
	s.in = nil
	s.out = nil

	*shadow = s
}

// Poke writes buffer contents to the execution context memory, including its
// Shadow if present, at a given offset.
func (ctx *ExecCtx) Poke(off int, buf []byte) {
	if ctx.MMU != nil {
		ctx.MMU()
	}

	addr := ctx.Memory.Start()
	ctx.Memory.Write(addr, off, buf)

	if ctx.Shadow != nil {
		ctx.Shadow.Poke(off, buf)
		ctx.MMU()
	}
}

// Peek reads execution context memory, at a given offset, into buf. When a
// Shadow is present the same memory is read from it as well and an error is
// returned in case of mismatch.
func (ctx *ExecCtx) Peek(off int, buf []byte) (err error) {
	if ctx.MMU != nil {
		ctx.MMU()
	}

	ctx.Memory.Read(ctx.Memory.Start(), off, buf)

	if ctx.Shadow == nil {
		return
	}

	shadow := make([]byte, len(buf))
	err = ctx.Shadow.Peek(off, shadow)

	// undo potential switch made by Peek
	ctx.MMU()

	if err == nil && !bytes.Equal(buf, shadow) {
		return errors.New("lockstep failure (memory)")
	}

	return
}

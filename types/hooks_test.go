package types_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Makpoc/gomigen/types"
)

func TestAbortFromContext(t *testing.T) {
	sentinel := errors.New("audit log failed")
	override := errors.New("override")

	t.Run("nil context is not aborted", func(t *testing.T) {
		var nilCtx context.Context
		err, aborted := types.AbortFromContext(nilCtx)
		if aborted || err != nil {
			t.Fatalf("got (%v, %v), want (nil, false)", err, aborted)
		}
	})

	t.Run("plain context is not aborted", func(t *testing.T) {
		err, aborted := types.AbortFromContext(context.Background())
		if aborted || err != nil {
			t.Fatalf("got (%v, %v), want (nil, false)", err, aborted)
		}
	})

	t.Run("aborted with non-nil error", func(t *testing.T) {
		ctx := types.WithAbort(context.Background(), sentinel)
		err, aborted := types.AbortFromContext(ctx)
		if !aborted || !errors.Is(err, sentinel) {
			t.Fatalf("got (%v, %v), want (%v, true)", err, aborted, sentinel)
		}
	})

	t.Run("aborted with nil error", func(t *testing.T) {
		ctx := types.WithAbort(context.Background(), nil)
		err, aborted := types.AbortFromContext(ctx)
		if !aborted || err != nil {
			t.Fatalf("got (%v, %v), want (nil, true)", err, aborted)
		}
	})

	t.Run("child context inherits abort", func(t *testing.T) {
		type key struct{}
		ctx := context.WithValue(types.WithAbort(context.Background(), sentinel), key{}, "v")
		err, aborted := types.AbortFromContext(ctx)
		if !aborted || !errors.Is(err, sentinel) {
			t.Fatalf("got (%v, %v), want (%v, true)", err, aborted, sentinel)
		}
	})

	t.Run("latest WithAbort wins", func(t *testing.T) {
		ctx := types.WithAbort(types.WithAbort(context.Background(), sentinel), override)
		err, aborted := types.AbortFromContext(ctx)
		if !aborted || !errors.Is(err, override) {
			t.Fatalf("got (%v, %v), want (%v, true)", err, aborted, override)
		}
	})
}

package types

import "context"

// Hook represents the interface that can be passed to a generated middleware.
type Hook interface {
	// OnEntry is invoked immediately after entering the function.
	//
	// The returned context is passed to the other hook methods. If the
	// function's first argument is of type context.Context it is passed
	// to the OnEntry hook and is reassigned to the returned context.
	// As such the OnEntry hook must at least return the received context
	// even if it does not use it for anything else.
	//
	// To stop the wrapped method from being invoked, return a context
	// wrapped with WithAbort. When aborted, OnExit is not called.
	OnEntry(context.Context, MethodInfo) context.Context
	// OnExit is invoked just before the middleware function returns.
	//
	// If the function returns an error as its last return parameter that
	// error will be passed to the hook.
	//
	// If the function's last return parameter is not of type error or
	// the returned error is nil the hook will receive nil.
	OnExit(context.Context, MethodInfo, error)
}

type abortKey struct{}

// WithAbort returns a copy of ctx that instructs a generated middleware to
// skip invoking the wrapped method after OnEntry returns. If the wrapped
// method's last return value is an error, err is returned in that position
// along with zero values for any other return values.
func WithAbort(ctx context.Context, err error) context.Context {
	return context.WithValue(ctx, abortKey{}, &err)
}

// AbortFromContext returns the abort error stored by WithAbort, if any, and
// reports whether invocation of the wrapped method should be skipped.
func AbortFromContext(ctx context.Context) (error, bool) {
	if ctx == nil {
		return nil, false
	}
	errPtr, ok := ctx.Value(abortKey{}).(*error)
	if !ok || errPtr == nil {
		return nil, false
	}
	return *errPtr, true
}

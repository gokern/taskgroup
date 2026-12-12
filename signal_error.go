package taskgroup

import (
	"errors"
	"os"
)

var _ os.Signal = signalError{} //nolint:exhaustruct_v5

type signalError struct {
	sig os.Signal
}

func (s signalError) String() string {
	return s.sig.String()
}

func (signalError) Signal() {}

func (s signalError) Error() string {
	return s.sig.String()
}

// IsSignalError reports whether err contains an error returned by SignalTask.
// It answers presence: an error that joins the signal with an unrelated failure
// still contains it. To get the signal apart from the failures of a run, use
// [TaskGroup.RunWithSignal].
func IsSignalError(err error) bool {
	_, ok := errors.AsType[signalError](err)

	return ok
}

// SignalFromError returns the signal contained in err, and reports whether
// one was found. If err does not wrap a signal error, it returns nil, false.
func SignalFromError(err error) (os.Signal, bool) {
	if signalErr, ok := errors.AsType[signalError](err); ok {
		return signalErr.sig, true
	}

	return nil, false
}

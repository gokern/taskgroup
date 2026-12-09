package taskgroup

import (
	"errors"
	"os"

	"github.com/gokern/werr/v2"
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
// still contains it. To decide whether a run ended only because of a signal,
// use SignalOnly.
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

// SignalOnly returns the signal err carries when err carries nothing else, and
// reports whether it did. A nil err, an error with any leaf that is not a
// signal error, and an error too deep or too wide to inspect completely all
// return nil, false.
//
// It answers exclusivity, which is the question "did this run stop because
// the process was asked to?". IsSignalError and SignalFromError answer
// presence, and the two diverge on an error the group produces deliberately:
// when a task panics after shutdown began, Run joins the panic onto the signal
// that began it, so the panic is not the outcome that goes missing. A presence
// test calls that run a clean stop; SignalOnly calls it a failure.
//
// Wrappers do not change the answer: a signal error wrapped with fmt.Errorf or
// a stack-carrying error is still a signal error, and a join is one only when
// every branch is.
//
//	if err := tasks.Run(ctx); err != nil {
//	    if sig, ok := taskgroup.SignalOnly(err); ok {
//	        log.Printf("stopped on %v", sig)
//
//	        return
//	    }
//
//	    log.Fatal(err)
//	}
func SignalOnly(err error) (os.Signal, bool) {
	var found os.Signal

	only := werr.EveryLeaf(err, func(leaf error) bool {
		sig, ok := SignalFromError(leaf)
		if ok {
			found = sig
		}

		return ok
	})

	if !only {
		return nil, false
	}

	return found, true
}

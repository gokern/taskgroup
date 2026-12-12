package taskgroup_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/gokern/panics"
	"github.com/stretchr/testify/require"

	"github.com/gokern/taskgroup"
)

func TestIsSignalError(t *testing.T) {
	t.Parallel()

	t.Run("when signal error", func(t *testing.T) {
		t.Parallel()

		require.True(t, taskgroup.IsSignalError(taskgroup.NewSignalError(os.Interrupt)))
	})

	t.Run("when wrapped signal error", func(t *testing.T) {
		t.Parallel()

		require.True(
			t,
			taskgroup.IsSignalError(
				fmt.Errorf("wrapped: %w", taskgroup.NewSignalError(os.Interrupt)),
			),
		)
	})

	t.Run("when there is no signal error", func(t *testing.T) {
		t.Parallel()

		require.False(t, taskgroup.IsSignalError(errors.New("not a signal error")))
	})
}

func TestSignalTask(t *testing.T) {
	t.Parallel()

	t.Run("context canceled is a clean stop", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		tg := taskgroup.New()
		tg.Add(taskgroup.SignalTask())

		// The task returns ctx.Err(), but the run was canceled, so the group
		// drops it: the caller asked for the stop and knows it did.
		require.NoError(t, tg.Run(ctx))
	})
}

func TestSignalFromError(t *testing.T) {
	t.Parallel()

	t.Run("when signal error", func(t *testing.T) {
		t.Parallel()

		sig, ok := taskgroup.SignalFromError(taskgroup.NewSignalError(os.Interrupt))
		require.True(t, ok)
		require.Equal(t, os.Interrupt, sig)
	})

	t.Run("when wrapped signal error", func(t *testing.T) {
		t.Parallel()

		sig, ok := taskgroup.SignalFromError(
			fmt.Errorf("wrapped: %w", taskgroup.NewSignalError(os.Interrupt)),
		)
		require.True(t, ok)
		require.Equal(t, os.Interrupt, sig)
	})

	t.Run("when there is no signal error", func(t *testing.T) {
		t.Parallel()

		sig, ok := taskgroup.SignalFromError(errors.New("not a signal error"))
		require.False(t, ok)
		require.Nil(t, sig)
	})
}

func TestTaskGroup_RunWithSignal(t *testing.T) {
	t.Parallel()

	signalTask := func(tg *taskgroup.TaskGroup) {
		tg.AddFunc(func(context.Context) error {
			return taskgroup.NewSignalError(os.Interrupt)
		})
	}

	t.Run("a signal alone is not a failure", func(t *testing.T) {
		t.Parallel()

		tg := taskgroup.New()
		signalTask(tg)

		sig, err := tg.RunWithSignal(context.Background())
		require.NoError(t, err)
		require.Equal(t, os.Interrupt, sig)
	})

	t.Run("a signal and a failing deferred function", func(t *testing.T) {
		t.Parallel()

		closeErr := errors.New("close failed")

		tg := taskgroup.New()
		signalTask(tg)
		tg.Defer(func(error) error { return closeErr })

		sig, err := tg.RunWithSignal(context.Background())
		require.Equal(t, os.Interrupt, sig)
		require.ErrorIs(t, err, closeErr)
		require.False(t, taskgroup.IsSignalError(err), "the signal is reported once, as sig")
	})

	t.Run("a signal and a panic recovered after the stop", func(t *testing.T) {
		t.Parallel()

		stopped := make(chan struct{})

		tg := taskgroup.New()
		signalTask(tg)
		tg.Add(taskgroup.NewTask(func(context.Context) error {
			<-stopped
			panic("late panic")
		}).Interrupt(func(error) { close(stopped) }))

		sig, err := tg.RunWithSignal(context.Background())
		require.Equal(t, os.Interrupt, sig)
		require.Error(t, err)
		require.True(t, panics.Is(err))
		require.False(t, taskgroup.IsSignalError(err))
	})

	t.Run("no signal, a task failure", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("task failed")

		tg := taskgroup.New()
		tg.AddFunc(func(context.Context) error { return failure })

		sig, err := tg.RunWithSignal(context.Background())
		require.Nil(t, sig)
		require.ErrorIs(t, err, failure)
	})

	t.Run("no signal, a clean stop", func(t *testing.T) {
		t.Parallel()

		tg := taskgroup.New()
		tg.Add(taskgroup.SignalTask())

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		sig, err := tg.RunWithSignal(ctx)
		require.Nil(t, sig)
		require.NoError(t, err)
	})

	t.Run("Run still reports the signal in its joined error", func(t *testing.T) {
		t.Parallel()

		tg := taskgroup.New()
		signalTask(tg)

		err := tg.Run(context.Background())
		require.Error(t, err)

		sig, ok := taskgroup.SignalFromError(err)
		require.True(t, ok)
		require.Equal(t, os.Interrupt, sig)
	})
}

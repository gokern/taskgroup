package taskgroup_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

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

func TestSignalOnly(t *testing.T) {
	t.Parallel()

	t.Run("a signal error", func(t *testing.T) {
		t.Parallel()

		sig, ok := taskgroup.SignalOnly(taskgroup.NewSignalError(os.Interrupt))
		require.True(t, ok)
		require.Equal(t, os.Interrupt, sig)
	})

	t.Run("a wrapped signal error", func(t *testing.T) {
		t.Parallel()

		sig, ok := taskgroup.SignalOnly(
			fmt.Errorf("wrapped: %w", taskgroup.NewSignalError(os.Interrupt)),
		)
		require.True(t, ok)
		require.Equal(t, os.Interrupt, sig)
	})

	t.Run("a join of signal errors", func(t *testing.T) {
		t.Parallel()

		sig, ok := taskgroup.SignalOnly(errors.Join(
			taskgroup.NewSignalError(os.Interrupt),
			taskgroup.NewSignalError(os.Interrupt),
		))
		require.True(t, ok)
		require.Equal(t, os.Interrupt, sig)
	})

	t.Run("one dissenting branch of a join condemns the whole", func(t *testing.T) {
		t.Parallel()

		joined := errors.Join(taskgroup.NewSignalError(os.Interrupt), errors.New("task failed"))

		require.True(
			t,
			taskgroup.IsSignalError(joined),
			"presence still holds; that is the difference",
		)

		sig, ok := taskgroup.SignalOnly(joined)
		require.False(t, ok)
		require.Nil(t, sig)
	})

	t.Run("not a signal error", func(t *testing.T) {
		t.Parallel()

		sig, ok := taskgroup.SignalOnly(errors.New("not a signal error"))
		require.False(t, ok)
		require.Nil(t, sig)
	})

	t.Run("nil", func(t *testing.T) {
		t.Parallel()

		sig, ok := taskgroup.SignalOnly(nil)
		require.False(t, ok)
		require.Nil(t, sig)
	})

	t.Run("a panic recovered after the signal stopped the group is a failure", func(t *testing.T) {
		t.Parallel()

		stopped := make(chan struct{})

		tg := taskgroup.New()
		tg.AddFunc(func(context.Context) error {
			return taskgroup.NewSignalError(os.Interrupt)
		})
		tg.Add(taskgroup.NewTask(func(context.Context) error {
			<-stopped
			panic("late panic")
		}).Interrupt(func(error) { close(stopped) }))

		err := tg.Run(context.Background())
		require.Error(t, err)
		require.True(
			t,
			taskgroup.IsSignalError(err),
			"the signal that began the stop is still in the result",
		)

		sig, ok := taskgroup.SignalOnly(err)
		require.False(t, ok, "the panic is a failure, not a clean stop")
		require.Nil(t, sig)
	})
}

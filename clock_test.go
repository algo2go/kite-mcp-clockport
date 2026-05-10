package clockport

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Real implementation tests live alongside the port. FakeClock tests
// remain in github.com/zerodha/kite-mcp-server/testutil/clock_test.go
// where the fake implementation lives.

func TestRealClock_NowMonotonic(t *testing.T) {
	t.Parallel()
	c := RealClock{}
	before := c.Now()
	time.Sleep(time.Millisecond)
	after := c.Now()
	assert.True(t, !after.Before(before), "RealClock.Now should not move backward")
}

func TestRealClock_Ticker(t *testing.T) {
	t.Parallel()
	c := RealClock{}
	tk := c.NewTicker(5 * time.Millisecond)
	defer tk.Stop()
	select {
	case <-tk.C():
		// Got a tick — pass.
	case <-time.After(500 * time.Millisecond):
		t.Fatal("real ticker did not fire within 500ms")
	}
}

func TestRealTicker_StopIdempotent(t *testing.T) {
	t.Parallel()
	tk := RealClock{}.NewTicker(time.Second)
	tk.Stop()
	tk.Stop() // must not panic on second call
	require.NotNil(t, tk)
}

// Compile-time assertion: RealClock implements Clock.
var _ Clock = RealClock{}

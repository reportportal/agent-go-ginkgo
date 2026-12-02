package main

import (
	"context"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/reportportal/goRP/v5/pkg/gorp"
)

// TestMain keeps every test, and every wrapper or worker process a test starts, from sending the
// usage event to Google Analytics.
func TestMain(m *testing.M) {
	_ = os.Setenv(gorp.AnalyticsDisableEnv, "1")
	os.Exit(m.Run())
}

func TestStartLaunchStartEventSendsAgentNameAndWaits(t *testing.T) {
	orig := sendLaunchStartEvent
	t.Cleanup(func() { sendLaunchStartEvent = orig })

	var calls atomic.Int32
	release := make(chan struct{})
	sendLaunchStartEvent = func(_ context.Context, name, version string) error {
		calls.Add(1)
		if name != agentName || version != buildVersion() {
			t.Errorf("event for %s %s, want %s %s", name, version, agentName, buildVersion())
		}
		<-release
		return context.DeadlineExceeded // a failure is never an error of the run
	}

	wait := startLaunchStartEvent()
	waited := make(chan struct{})
	go func() {
		wait()
		close(waited)
	}()

	select {
	case <-waited:
		t.Fatal("wait returned before the event finished")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case <-waited:
	case <-time.After(5 * time.Second):
		t.Fatal("wait did not return after the event finished")
	}
	if calls.Load() != 1 {
		t.Fatalf("event sent %d times, want 1", calls.Load())
	}
}

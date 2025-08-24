package engine_test

import (
	"gopulse/internal/custom"
	"gopulse/internal/engine"
	"testing"
	"time"
)

func TestGoPulseWithCustomCall(t *testing.T) {
	gp := &engine.GoPulse{
		MaxRPS:         10,
		StartRPS:       1,
		CurrentRPS:     1,
		RampUpSpeed:    1,
		RampUpInterval: 1 * time.Second,
		TestDuration:   30 * time.Second,
		CustomCall:     custom.MakeRecommenderRequest,
	}

	gp.Start()

	t.Logf("Test finished. Success: %d, Failure: %d", gp.SuccessCount, gp.FailureCount)
	// Basic assertion: at least one request should have been attempted.
	if gp.SuccessCount+gp.FailureCount == 0 {
		t.Error("GoPulse did not seem to run, no requests were made.")
	}
}

package main

import (
	"testing"
	"time"
)

func TestWatchStart_RejectsZeroInterval(t *testing.T) {
	if err := runWatchStart(newWatchCmd(), 0, true); err == nil {
		t.Fatal("expected an error for --interval 0, which used to panic")
	}
	if err := runWatchStart(newWatchCmd(), 500*time.Millisecond, true); err == nil {
		t.Fatal("expected an error for a sub-second interval")
	}
}

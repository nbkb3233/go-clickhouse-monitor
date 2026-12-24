package main

import "testing"

func TestIsOnline(t *testing.T) {
	if !isOnline(200) {
		t.Error("200 should mean online")
	}

	if isOnline(503) {
		t.Error("503 should mean unavailable")
	}
}

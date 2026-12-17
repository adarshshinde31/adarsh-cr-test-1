package main

import "testing"

func TestFixtureDeliverySlots(t *testing.T) {
	if got := fixtureDeliverySlots(7, 3); got != 3 {
		t.Fatalf("delivery slots = %d, want 3", got)
	}
	if got := fixtureDeliverySlots(7, 0); got != 0 {
		t.Fatalf("invalid batch size produced %d slots", got)
	}
}

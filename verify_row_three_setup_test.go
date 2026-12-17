package main

import "testing"

func TestFixtureDeliverySlotsForEmptyInput(t *testing.T) {
	if got := fixtureDeliverySlots(0, 3); got != 0 {
		t.Fatalf("empty batch produced %d delivery slots", got)
	}
}

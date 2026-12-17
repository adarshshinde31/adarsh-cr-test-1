package main

import "testing"

func TestFixtureDeliverySlotsForEmptyInput(t *testing.T) {
	if got := fixtureDeliverySlots(0, 3); got != 0 {
		t.Fatalf("empty batch produced %d delivery slots", got)
	}
}

func TestFixtureDeliverySlotsForPartialBatch(t *testing.T) {
	if got := fixtureDeliverySlots(7, 3); got != 3 {
		t.Fatalf("partial batch produced %d delivery slots", got)
	}
}

func TestFixtureDeliverySlotsForSingleItem(t *testing.T) {
	if got := fixtureDeliverySlots(1, 3); got != 1 {
		t.Fatalf("single item produced %d delivery slots", got)
	}
}

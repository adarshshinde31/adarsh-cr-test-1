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

func TestFixtureCappedDeliverySlots(t *testing.T) {
	for _, test := range []struct {
		name string
		max  int
		want int
	}{
		{"zero available slots", 0, 0},
		{"insufficient slots", 2, 2},
		{"surplus slots", 5, 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := fixtureCappedDeliverySlots(7, 3, test.max); got != test.want {
				t.Fatalf("got %d delivery slots, want %d", got, test.want)
			}
		})
	}
}

func TestFixtureRemainingItems(t *testing.T) {
	for _, test := range []struct {
		name string
		max  int
		want int
	}{
		{"delivery paused", 0, 7},
		{"two batches delivered", 2, 1},
		{"all batches delivered", 3, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := fixtureRemainingItems(7, 3, test.max); got != test.want {
				t.Fatalf("got %d remaining items, want %d", got, test.want)
			}
		})
	}
}

func TestFixtureRetainsItemsWhenBatchSizeIsInvalid(t *testing.T) {
	if got := fixtureRemainingItems(7, 0, 2); got != 7 {
		t.Fatalf("got %d remaining items, want 7", got)
	}
}

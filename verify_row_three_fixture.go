package main

func fixtureDeliverySlots(items, batchSize int) int {
	if items <= 0 || batchSize <= 0 {
		return 0
	}
	return 1 + (items-1)/batchSize
}

func fixtureCappedDeliverySlots(items, batchSize, maxSlots int) int {
	if maxSlots <= 0 {
		return 0
	}
	slots := fixtureDeliverySlots(items, batchSize)
	if slots > maxSlots {
		return maxSlots
	}
	return slots
}

func fixtureRemainingItems(items, batchSize, maxSlots int) int {
	if items <= 0 {
		return 0
	}
	if batchSize <= 0 || maxSlots <= 0 {
		return items
	}
	if fixtureDeliverySlots(items, batchSize) <= maxSlots {
		return 0
	}
	return items - maxSlots*batchSize
}

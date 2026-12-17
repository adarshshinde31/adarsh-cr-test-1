package main

func fixtureDeliverySlots(items, batchSize int) int {
	if items <= 0 || batchSize <= 0 {
		return 0
	}
	return 1 + (items-1)/batchSize
}

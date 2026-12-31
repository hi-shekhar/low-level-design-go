package main

import (
	"fmt"
	"log"

	"github.com/hi-shekhar/low-level-design-go/solid/dip"
)

func main() {
	if err := runDipDemo(); err != nil {
		log.Fatalf("dip demo failed: %v", err)
	}
}

func runDipDemo() error {
	priceProvider := dip.NewStaticFuelPriceProvider(map[string]float64{
		"TRK-10": 1.65,
		"VAN-20": 0.34,
	})
	ledger := dip.NewInMemoryTripLedger()
	service := dip.NewDispatchService(priceProvider, ledger)

	first, err := service.Dispatch(dip.TripDispatchRequest{
		TripID:          "TRP-101",
		VehicleID:       "TRK-10",
		DistanceKm:      240,
		FuelUnitsNeeded: 62,
	})
	if err != nil {
		return fmt.Errorf("dispatch first trip: %w", err)
	}

	second, err := service.Dispatch(dip.TripDispatchRequest{
		TripID:          "TRP-102",
		VehicleID:       "VAN-20",
		DistanceKm:      110,
		FuelUnitsNeeded: 26,
	})
	if err != nil {
		return fmt.Errorf("dispatch second trip: %w", err)
	}

	fmt.Printf("Dispatched: %+v\n", []dip.TripDispatchRecord{first, second})
	fmt.Printf("Ledger count: %d\n", len(ledger.ListAll()))

	return nil
}

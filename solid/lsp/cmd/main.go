package main

import (
	"fmt"
	"log"

	"github.com/hi-shekhar/low-level-design-go/solid/lsp"
)

func main() {
	if err := runLspDemo(); err != nil {
		log.Fatalf("lsp demo failed: %v", err)
	}
}

func runLspDemo() error {
	truck, err := lsp.NewDieselTruck("TRK-1", "Volvo FH", 10000, 300, 120, 1200)
	if err != nil {
		return fmt.Errorf("create diesel truck: %w", err)
	}

	van, err := lsp.NewElectricVan("VAN-1", "Sprinter EV", 4500, 65, 320)
	if err != nil {
		return fmt.Errorf("create electric van: %w", err)
	}

	// Both satisfy FleetVehicle: substitutable in shift execution.
	fleet := []lsp.FleetVehicle{truck, van}
	if err := lsp.RunFleetShift(fleet, 150); err != nil {
		return fmt.Errorf("run fleet shift: %w", err)
	}

	// Only fuel-capable vehicles are passed to fuel top-up (compile-time safe, no casts).
	fuelReport, err := lsp.TopUpFuelFleet([]lsp.RefuelableFleetVehicle{truck}, 250)
	if err != nil {
		return fmt.Errorf("top up fuel fleet: %w", err)
	}

	fmt.Println("Post-shift odometers:")
	for _, v := range fleet {
		fmt.Printf("  %s: %.0f km\n", v.ID(), v.OdometerKm())
	}
	fmt.Printf("Fuel top-up (L): %v\n", fuelReport)

	return nil
}

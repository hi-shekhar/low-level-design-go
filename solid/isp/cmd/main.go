package main

import (
	"fmt"
	"log"

	"github.com/hi-shekhar/low-level-design-go/solid/isp"
)

func main() {
	if err := runIspDemo(); err != nil {
		log.Fatalf("isp demo failed: %v", err)
	}
}

func runIspDemo() error {
	truck, err := isp.NewServiceTruck("TRK-10", "Freightliner M2", 250, 180)
	if err != nil {
		return fmt.Errorf("create service truck: %w", err)
	}
	van := isp.NewElectricVan("VAN-20", "Rivian EDV", 55)

	if err := isp.DispatchRoutes([]isp.Drivable{truck, van}, 75); err != nil {
		return fmt.Errorf("dispatch routes: %w", err)
	}

	fuelReport, err := isp.RefuelAtPump([]isp.Refuelable{truck}, 100)
	if err != nil {
		return fmt.Errorf("refuel at pump: %w", err)
	}

	chargeReport, err := isp.ChargeAtDock([]isp.Rechargeable{van}, 30)
	if err != nil {
		return fmt.Errorf("charge at dock: %w", err)
	}

	checks := isp.InspectFleet([]isp.DiagnosticCapable{truck, van})

	fmt.Printf("Refueled: %v\n", fuelReport)
	fmt.Printf("Charged: %v\n", chargeReport)
	fmt.Printf("Diagnostics: %v\n", checks)

	return nil
}

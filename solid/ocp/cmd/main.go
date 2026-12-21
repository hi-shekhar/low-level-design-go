package main

import (
	"fmt"
	"log"

	"github.com/hi-shekhar/low-level-design-go/solid/ocp"
)

func main() {
	if err := runOcpDemo(); err != nil {
		log.Fatalf("ocp demo failed: %v", err)
	}
}

func runOcpDemo() error {
	calculator, err := ocp.NewTripCostCalculator(0.08)
	if err != nil {
		return fmt.Errorf("create calculator: %w", err)
	}

	trip := ocp.TripMetrics{
		DistanceKm:      350,
		AverageSpeedKmh: 95,
		PayloadTons:     12,
	}

	petrol, err := ocp.NewPetrolStrategy(9.5, 1.65)
	if err != nil {
		return fmt.Errorf("create petrol strategy: %w", err)
	}

	electric, err := ocp.NewElectricStrategy(22, 0.32)
	if err != nil {
		return fmt.Errorf("create electric strategy: %w", err)
	}

	hydrogen, err := ocp.NewHydrogenStrategy(5.8, 11.5)
	if err != nil {
		return fmt.Errorf("create hydrogen strategy: %w", err)
	}

	strategies := []ocp.FuelConsumptionStrategy{
		petrol,
		electric,
		hydrogen,
	}

	fmt.Printf(
		"Trip: %.0f km @ %.0f km/h (%.0ft payload)\n",
		trip.DistanceKm,
		trip.AverageSpeedKmh,
		trip.PayloadTons,
	)

	for _, strategy := range strategies {
		report, err := calculator.Calculate(trip, strategy)
		if err != nil {
			return fmt.Errorf("calculate %s cost: %w", strategy.FuelType(), err)
		}
		fmt.Printf(
			"[%s] %.2f %s is $%.2f\n",
			report.FuelType,
			report.UnitsConsumed,
			report.Unit,
			report.TotalCost,
		)
	}

	return nil
}

package ocp_test

import (
	"errors"
	"math"
	"testing"

	"github.com/hi-shekhar/low-level-design-go/solid/ocp"
)

// lpgStrategy demonstrates extending TripCostCalculator with a custom strategy
// in Go (which requires a named type rather than an inline object literal).
type lpgStrategy struct{}

func (lpgStrategy) FuelType() string { return "LPG" }
func (lpgStrategy) Unit() ocp.FuelUnit {
	return ocp.UnitLiters
}
func (lpgStrategy) CalculateConsumption(m ocp.TripMetrics) float64 {
	return m.DistanceKm * 0.12
}
func (lpgStrategy) CalculateCost(units float64) float64 {
	return units * 0.9
}

func TestOpenClosedPrinciple_FleetFuelCosting(t *testing.T) {
	baseTrip := ocp.TripMetrics{
		DistanceKm:      200,
		AverageSpeedKmh: 80,
		PayloadTons:     1,
	}

	t.Run("calculates petrol trip consumption and taxed cost", func(t *testing.T) {
		calculator, err := ocp.NewTripCostCalculator(0.1)
		if err != nil {
			t.Fatalf("unexpected calculator error: %v", err)
		}
		petrol, err := ocp.NewPetrolStrategy(10, 1.5)
		if err != nil {
			t.Fatalf("unexpected petrol error: %v", err)
		}

		got, err := calculator.Calculate(baseTrip, petrol)
		if err != nil {
			t.Fatalf("unexpected calculate error: %v", err)
		}

		want := ocp.TripCostReport{
			FuelType:      "PETROL",
			Unit:          ocp.UnitLiters,
			UnitsConsumed: 20,
			TotalCost:     33,
		}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("calculates electric strategy above 90 km/h", func(t *testing.T) {
		calculator, err := ocp.NewTripCostCalculator(0)
		if err != nil {
			t.Fatalf("unexpected calculator error: %v", err)
		}
		electric, err := ocp.NewElectricStrategy(20, 0.3)
		if err != nil {
			t.Fatalf("unexpected electric error: %v", err)
		}

		fastTrip := baseTrip
		fastTrip.AverageSpeedKmh = 110

		got, err := calculator.Calculate(fastTrip, electric)
		if err != nil {
			t.Fatalf("unexpected calculate error: %v", err)
		}

		want := ocp.TripCostReport{
			FuelType:      "ELECTRIC",
			Unit:          ocp.UnitKilowattHours,
			UnitsConsumed: 40,
			TotalCost:     12,
		}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("extends functionality with HydrogenStrategy without modifying TripCostCalculator", func(t *testing.T) {
		calculator, err := ocp.NewTripCostCalculator(0.05)
		if err != nil {
			t.Fatalf("unexpected calculator error: %v", err)
		}
		hydrogen, err := ocp.NewHydrogenStrategy(6, 12)
		if err != nil {
			t.Fatalf("unexpected hydrogen error: %v", err)
		}

		heavyTrip := baseTrip
		heavyTrip.PayloadTons = 12

		got, err := calculator.Calculate(heavyTrip, hydrogen)
		if err != nil {
			t.Fatalf("unexpected calculate error: %v", err)
		}

		want := ocp.TripCostReport{
			FuelType:      "HYDROGEN",
			Unit:          ocp.UnitKilograms,
			UnitsConsumed: 12,
			TotalCost:     151.2,
		}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("accepts a custom strategy conforming to FuelConsumptionStrategy", func(t *testing.T) {
		calculator, err := ocp.NewTripCostCalculator(0)
		if err != nil {
			t.Fatalf("unexpected calculator error: %v", err)
		}

		got, err := calculator.Calculate(baseTrip, lpgStrategy{})
		if err != nil {
			t.Fatalf("unexpected calculate error: %v", err)
		}

		want := ocp.TripCostReport{
			FuelType:      "LPG",
			Unit:          ocp.UnitLiters,
			UnitsConsumed: 24,
			TotalCost:     21.6,
		}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("rejects invalid configuration and trip metrics", func(t *testing.T) {
		if _, err := ocp.NewTripCostCalculator(-0.1); !errors.Is(err, ocp.ErrInvalidTaxRate) {
			t.Errorf("expected ErrInvalidTaxRate, got %v", err)
		}

		if _, err := ocp.NewHydrogenStrategy(0, 12); !errors.Is(err, ocp.ErrInvalidHydrogenRates) {
			t.Errorf("expected ErrInvalidHydrogenRates, got %v", err)
		}

		calculator, _ := ocp.NewTripCostCalculator(0)
		petrol, _ := ocp.NewPetrolStrategy(10, 1.5)

		zeroDistTrip := baseTrip
		zeroDistTrip.DistanceKm = 0
		if _, err := calculator.Calculate(zeroDistTrip, petrol); !errors.Is(err, ocp.ErrInvalidDistance) {
			t.Errorf("expected ErrInvalidDistance for 0 km, got %v", err)
		}

		nanDistTrip := baseTrip
		nanDistTrip.DistanceKm = math.NaN()
		if _, err := calculator.Calculate(nanDistTrip, petrol); !errors.Is(err, ocp.ErrInvalidDistance) {
			t.Errorf("expected ErrInvalidDistance for NaN km, got %v", err)
		}
	})
}

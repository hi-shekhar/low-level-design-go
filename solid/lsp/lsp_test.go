package lsp_test

import (
	"errors"
	"testing"

	"github.com/hi-shekhar/low-level-design-go/solid/lsp"
)

func TestLiskovSubstitutionPrinciple_FleetVehicles(t *testing.T) {
	t.Run("substitutes DieselTruck and ElectricVan in RunFleetShift without altering invariants", func(t *testing.T) {
		truck, err := lsp.NewDieselTruck("TRK-1", "Volvo FH", 1000, 300, 100, 1000)
		if err != nil {
			t.Fatalf("unexpected truck error: %v", err)
		}
		van, err := lsp.NewElectricVan("VAN-1", "EV Van", 2000, 80, 350)
		if err != nil {
			t.Fatalf("unexpected van error: %v", err)
		}

		fleet := []lsp.FleetVehicle{truck, van}
		if err := lsp.RunFleetShift(fleet, 150); err != nil {
			t.Fatalf("unexpected shift error: %v", err)
		}

		if truck.OdometerKm() != 1150 {
			t.Errorf("got truck odometer %.0f, want 1150", truck.OdometerKm())
		}
		if van.OdometerKm() != 2150 {
			t.Errorf("got van odometer %.0f, want 2150", van.OdometerKm())
		}
	})

	t.Run("clamps refuel and recharge amounts to capacity", func(t *testing.T) {
		truck, err := lsp.NewDieselTruck("TRK-2", "MAN TGX", 0, 200, 180, 900)
		if err != nil {
			t.Fatalf("unexpected truck error: %v", err)
		}
		van, err := lsp.NewElectricVan("VAN-2", "e-Transit", 0, 90, 300)
		if err != nil {
			t.Fatalf("unexpected van error: %v", err)
		}

		report, err := lsp.TopUpFuelFleet([]lsp.RefuelableFleetVehicle{truck}, 100)
		if err != nil {
			t.Fatalf("unexpected top-up error: %v", err)
		}
		addedCharge, err := van.Recharge(50)
		if err != nil {
			t.Fatalf("unexpected recharge error: %v", err)
		}

		if report["TRK-2"] != 20 {
			t.Errorf("got added fuel %.0f, want 20", report["TRK-2"])
		}
		if truck.FuelLevelLiters() != 200 {
			t.Errorf("got fuel level %.0f, want 200", truck.FuelLevelLiters())
		}
		if addedCharge != 10 {
			t.Errorf("got added charge %.0f, want 10", addedCharge)
		}
		if van.ChargePercent() != 100 {
			t.Errorf("got charge percent %.0f, want 100", van.ChargePercent())
		}
	})

	t.Run("rejects invalid trip distances without mutating odometer", func(t *testing.T) {
		truck, err := lsp.NewDieselTruck("TRK-3", "Scania R", 5000, 250, 100, 1100)
		if err != nil {
			t.Fatalf("unexpected truck error: %v", err)
		}

		err = lsp.RunFleetShift([]lsp.FleetVehicle{truck}, 0)
		if !errors.Is(err, lsp.ErrInvalidTripDistance) {
			t.Errorf("expected ErrInvalidTripDistance, got %v", err)
		}
		if truck.OdometerKm() != 5000 {
			t.Errorf("got odometer %.0f, want 5000", truck.OdometerKm())
		}
	})
}

package dip_test

import (
	"errors"
	"testing"

	"github.com/hi-shekhar/low-level-design-go/solid/dip"
)

type stubPriceProvider struct {
	price float64
}

func (p stubPriceProvider) GetPricePerUnit(string) (float64, error) {
	return p.price, nil
}

type spyTripLedger struct {
	recorded []string
}

func (l *spyTripLedger) Record(entry dip.TripDispatchRecord) error {
	l.recorded = append(l.recorded, entry.TripID)
	return nil
}

func (l *spyTripLedger) ListAll() []dip.TripDispatchRecord {
	return nil
}

func TestDependencyInversionPrinciple_DispatchService(t *testing.T) {
	t.Run("dispatches using injected abstractions and persists to the ledger", func(t *testing.T) {
		prices := dip.NewStaticFuelPriceProvider(map[string]float64{"TRK-1": 2.0})
		ledger := dip.NewInMemoryTripLedger()
		service := dip.NewDispatchService(prices, ledger)

		record, err := service.Dispatch(dip.TripDispatchRequest{
			TripID:          "TRP-1",
			VehicleID:       "TRK-1",
			DistanceKm:      100,
			FuelUnitsNeeded: 25,
		})
		if err != nil {
			t.Fatalf("unexpected dispatch error: %v", err)
		}

		if record.EstimatedCost != 50 {
			t.Errorf("got estimated cost %g, want 50", record.EstimatedCost)
		}
		if got := len(ledger.ListAll()); got != 1 {
			t.Errorf("got ledger length %d, want 1", got)
		}
	})

	t.Run("isolates high-level policy from low-level adapters via test doubles", func(t *testing.T) {
		prices := stubPriceProvider{price: 1.5}
		spyLedger := &spyTripLedger{}

		service := dip.NewDispatchService(prices, spyLedger)
		if _, err := service.Dispatch(dip.TripDispatchRequest{
			TripID:          "TRP-9",
			VehicleID:       "TRK-9",
			DistanceKm:      50,
			FuelUnitsNeeded: 10,
		}); err != nil {
			t.Fatalf("unexpected dispatch error: %v", err)
		}

		if len(spyLedger.recorded) != 1 || spyLedger.recorded[0] != "TRP-9" {
			t.Errorf("got recorded %v, want [TRP-9]", spyLedger.recorded)
		}
	})

	t.Run("rejects invalid trip metrics before touching the ledger", func(t *testing.T) {
		prices := dip.NewStaticFuelPriceProvider(map[string]float64{"TRK-1": 2.0})
		ledger := dip.NewInMemoryTripLedger()
		service := dip.NewDispatchService(prices, ledger)

		_, err := service.Dispatch(dip.TripDispatchRequest{
			TripID:          "TRP-BAD",
			VehicleID:       "TRK-1",
			DistanceKm:      0,
			FuelUnitsNeeded: 10,
		})
		if !errors.Is(err, dip.ErrInvalidDistanceFuel) {
			t.Errorf("expected ErrInvalidDistanceFuel, got %v", err)
		}
		if got := len(ledger.ListAll()); got != 0 {
			t.Errorf("got ledger length %d, want 0", got)
		}
	})
}

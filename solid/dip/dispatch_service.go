package dip

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrInvalidDistanceFuel = errors.New("trip distance and fuel units must be positive")
	ErrInvalidUnitPrice    = errors.New("invalid unit price for vehicle")
)

type DispatchService struct {
	priceProvider FuelPriceProvider
	ledger        TripLedger
}

func NewDispatchService(priceProvider FuelPriceProvider, ledger TripLedger) *DispatchService {
	return &DispatchService{
		priceProvider: priceProvider,
		ledger:        ledger,
	}
}

func (s *DispatchService) Dispatch(request TripDispatchRequest) (TripDispatchRecord, error) {
	if request.DistanceKm <= 0 || request.FuelUnitsNeeded <= 0 {
		return TripDispatchRecord{}, ErrInvalidDistanceFuel
	}

	unitPrice, err := s.priceProvider.GetPricePerUnit(request.VehicleID)

	if err != nil {
		return TripDispatchRecord{}, fmt.Errorf("get unit price for vehicle %s: %w", request.VehicleID, err)
	}

	if !finite(unitPrice) || unitPrice <= 0 {
		return TripDispatchRecord{}, fmt.Errorf("%w %s", ErrInvalidUnitPrice, request.VehicleID)
	}

	record := TripDispatchRecord{
		TripID:          request.TripID,
		VehicleID:       request.VehicleID,
		DistanceKm:      request.DistanceKm,
		FuelUnitsNeeded: request.FuelUnitsNeeded,
		EstimatedCost:   math.Round(request.FuelUnitsNeeded*unitPrice*100) / 100,
	}

	if err := s.ledger.Record(record); err != nil {
		return TripDispatchRecord{}, fmt.Errorf("record trip %s: %w", request.TripID, err)
	}

	return record, nil
}

func finite(n float64) bool {
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}

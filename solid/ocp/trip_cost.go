package ocp

import (
	"errors"
	"math"
)

var (
	ErrInvalidTaxRate  = errors.New("tax rate must be between 0 and 1")
	ErrInvalidDistance = errors.New("distance must be greater than zero")
	ErrNilStrategy     = errors.New("fuel consumption strategy is required")
)

type TripMetrics struct {
	DistanceKm, AverageSpeedKmh, PayloadTons float64
}

type FuelUnit string

const (
	UnitLiters        FuelUnit = "L"
	UnitKilowattHours FuelUnit = "kwh"
	UnitKilograms     FuelUnit = "kg"
)

type FuelConsumptionStrategy interface {
	FuelType() string
	Unit() FuelUnit
	// CalculateConsumption returns fuel/energy units consumed for the given trip.
	CalculateConsumption(metrics TripMetrics) float64
	// CalculateCost returns the monetary cost for the consumed units.
	CalculateCost(unitsConsumed float64) float64
}

type TripCostReport struct {
	FuelType                 string
	Unit                     FuelUnit
	UnitsConsumed, TotalCost float64
}

// Closed for modification when new powertrains are added; open via FuelConsumptionStrategy.
type TripCostCalculator struct {
	taxRate float64
}

// NewTripCostCalculator validates taxRate (0 <= taxRate < 1; pass 0 for no tax).
func NewTripCostCalculator(taxRate float64) (*TripCostCalculator, error) {
	if math.IsNaN(taxRate) || taxRate < 0 || taxRate >= 1 {
		return nil, ErrInvalidTaxRate
	}
	return &TripCostCalculator{taxRate: taxRate}, nil
}

func (c *TripCostCalculator) Calculate(
	metrics TripMetrics,
	strategy FuelConsumptionStrategy,
) (TripCostReport, error) {
	if strategy == nil {
		return TripCostReport{}, ErrNilStrategy
	}
	if math.IsNaN(metrics.DistanceKm) || metrics.DistanceKm <= 0 {
		return TripCostReport{}, ErrInvalidDistance
	}

	unitConsumption := strategy.CalculateConsumption(metrics)
	subtotal := strategy.CalculateCost(unitConsumption)
	totalCost := subtotal * (1 + c.taxRate)

	return TripCostReport{
		FuelType:      strategy.FuelType(),
		Unit:          strategy.Unit(),
		UnitsConsumed: roundToTwoDecimals(unitConsumption),
		TotalCost:     roundToTwoDecimals(totalCost),
	}, nil
}

func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}

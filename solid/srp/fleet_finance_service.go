package srp

import (
	"errors"
	"math"
)

const (
	DefaultUsefulLifeYears = 5.0
	DefaultSalvageRate     = 0.1
)

var (
	ErrInvalidDistance         = errors.New("distance must be greater than zero")
	ErrNegativeFuelCost        = errors.New("total fuel cost cannot be negative")
	ErrNilVehicle              = errors.New("vehicle is required")
	ErrInvalidFinanceParameter = errors.New("invalid depreciation parameters")
)

// ============================================================================
// ACTOR: ACCOUNTING / FINANCE TEAM
// Changes ONLY when tax, depreciation, or fuel cost policies change.
// ============================================================================

// FleetFinanceService performs pure financial calculations for fleet assets.
type FleetFinanceService struct{}

// NewFleetFinanceService constructs a stateless FleetFinanceService.
func NewFleetFinanceService() *FleetFinanceService {
	return &FleetFinanceService{}
}

// CalculateDepreciatedValue computes straight line asset depreciation.
// Pure method: zero side effects, trivial to unit test.
func (s *FleetFinanceService) CalculateDepreciatedValue(
	vehicle *Vehicle,
	yearsInService float64,
	usefulLifeYears float64,
	salvageRate float64,
) (int64, error) {
	if vehicle == nil {
		return 0, ErrNilVehicle
	}

	if !finite(yearsInService) || yearsInService < 0 || !finite(usefulLifeYears) || !finite(salvageRate) || usefulLifeYears <= 0 || salvageRate < 0 || salvageRate >= 1 {
		return 0, ErrInvalidFinanceParameter
	}

	salvageValue := float64(vehicle.PurchasePrice) * salvageRate
	if yearsInService >= usefulLifeYears {
		return int64(math.Round(salvageValue)), nil
	}

	annualDepreciation := (float64(vehicle.PurchasePrice) - salvageValue) / usefulLifeYears
	currentValue := float64(vehicle.PurchasePrice) - (annualDepreciation * yearsInService)

	return int64(math.Round(currentValue)), nil
}

// CalculateFuelCostPerKm computes fuel expenditure per kilometer.
func (s *FleetFinanceService) CalculateFuelCostPerKm(totalFuelCost, distanceKm float64) (float64, error) {
	if !finite(totalFuelCost) || totalFuelCost < 0 {
		return 0, ErrNegativeFuelCost
	}
	if !finite(distanceKm) || distanceKm <= 0 {
		return 0, ErrInvalidDistance
	}

	cost := totalFuelCost / distanceKm
	if !finite(cost) {
		return 0, ErrInvalidDistance
	}

	return math.Round(cost*100) / 100, nil
}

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
	ErrInvalidDistance  = errors.New("distance must be greater than zero")
	ErrNegativeFuelCost = errors.New("total fuel cost cannot be negative")
	ErrNilVehicle       = errors.New("vehicle is required")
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
) float64 {
	if vehicle == nil || usefulLifeYears <= 0 || salvageRate < 0 || salvageRate >= 1 {
		return 0
	}

	if yearsInService <= 0 {
		return roundToTwoDecimals(vehicle.PurchasePrice)
	}

	salvageValue := vehicle.PurchasePrice * salvageRate
	if yearsInService >= usefulLifeYears {
		return roundToTwoDecimals(salvageValue)
	}

	annualDepreciation := (vehicle.PurchasePrice - salvageValue) / usefulLifeYears
	currentValue := vehicle.PurchasePrice - (annualDepreciation * yearsInService)

	return roundToTwoDecimals(currentValue)
}

// CalculateFuelCostPerKm computes fuel expenditure per kilometer.
func (s *FleetFinanceService) CalculateFuelCostPerKm(totalFuelCost, distanceKm float64) (float64, error) {
	if totalFuelCost < 0 {
		return 0, ErrNegativeFuelCost
	}
	if distanceKm <= 0 {
		return 0, ErrInvalidDistance
	}

	return roundToTwoDecimals(totalFuelCost / distanceKm), nil
}

func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}

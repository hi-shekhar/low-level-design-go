package lsp

import (
	"errors"
	"math"
)

var (
	ErrInvalidCapacityAndRange = errors.New("capacity and range must be positive")
	ErrInvalidTripDistance     = errors.New("trip distance must be positive")
	ErrInvalidRefuelAmount     = errors.New("refuel amount must be positive")
)

type DieselTruck struct {
	id                 string
	model              string
	odometerKm         float64
	tankCapacityLiters float64
	fuelLevelLiters    float64
	maxRangeKm         float64
}

var (
	_ FleetVehicle           = (*DieselTruck)(nil)
	_ Refuelable             = (*DieselTruck)(nil)
	_ RefuelableFleetVehicle = (*DieselTruck)(nil)
)

func NewDieselTruck(
	id string,
	model string,
	initialOdometerKm float64,
	tankCapacityLiters float64,
	initialFuelLiters float64,
	maxRangeKm float64,
) (*DieselTruck, error) {
	if tankCapacityLiters <= 0 || maxRangeKm <= 0 {
		return nil, ErrInvalidCapacityAndRange
	}

	return &DieselTruck{
		id:                 id,
		model:              model,
		odometerKm:         initialOdometerKm,
		tankCapacityLiters: tankCapacityLiters,
		fuelLevelLiters:    clamp(initialFuelLiters, 0, tankCapacityLiters),
		maxRangeKm:         maxRangeKm,
	}, nil
}

func (t *DieselTruck) ID() string                  { return t.id }
func (t *DieselTruck) Model() string               { return t.model }
func (t *DieselTruck) OdometerKm() float64         { return t.odometerKm }
func (t *DieselTruck) MaxRangeKm() float64         { return t.maxRangeKm }
func (t *DieselTruck) TankCapacityLiters() float64 { return t.tankCapacityLiters }
func (t *DieselTruck) FuelLevelLiters() float64    { return t.fuelLevelLiters }

func (t *DieselTruck) RecordTrip(distanceKm float64) error {
	if distanceKm <= 0 {
		return ErrInvalidTripDistance
	}
	t.odometerKm += distanceKm
	return nil
}

func (t *DieselTruck) Refuel(liters float64) (float64, error) {
	if liters <= 0 {
		return 0, ErrInvalidRefuelAmount
	}
	space := t.tankCapacityLiters - t.fuelLevelLiters
	added := math.Min(space, liters)
	t.fuelLevelLiters += added
	return added, nil
}

func clamp(val, minVal, maxVal float64) float64 {
	return math.Min(math.Max(val, minVal), maxVal)
}

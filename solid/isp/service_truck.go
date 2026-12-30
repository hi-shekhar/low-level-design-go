package isp

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrTankCapacity = errors.New("tank capacity must be positive")
	ErrRefuelAmount = errors.New("refuel amount must be positive")
)

type ServiceTruck struct {
	id                 string
	model              string
	tankCapacityLiters float64
	odometerKm         float64
	fuelLiters         float64
}

var (
	_ Drivable          = (*ServiceTruck)(nil)
	_ Refuelable        = (*ServiceTruck)(nil)
	_ DiagnosticCapable = (*ServiceTruck)(nil)
)

func NewServiceTruck(id, model string, tankCapacityLiters, initialFuelLiters float64) (*ServiceTruck, error) {
	if tankCapacityLiters <= 0 {
		return nil, ErrTankCapacity
	}

	return &ServiceTruck{
		id:                 id,
		model:              model,
		tankCapacityLiters: tankCapacityLiters,
		fuelLiters:         clamp(initialFuelLiters, 0, tankCapacityLiters),
	}, nil
}

func (v *ServiceTruck) ID() string    { return v.id }
func (v *ServiceTruck) Model() string { return v.model }

func (v *ServiceTruck) Drive(distanceKm float64) error {
	if distanceKm <= 0 {
		return ErrInvalidDistance
	}
	v.odometerKm += distanceKm
	return nil
}

func (v *ServiceTruck) Refuel(liters float64) (float64, error) {
	if liters <= 0 {
		return 0, ErrRefuelAmount
	}
	added := math.Min(v.tankCapacityLiters-v.fuelLiters, liters)
	v.fuelLiters += added
	return added, nil
}

func (v *ServiceTruck) RunDiagnostics() []string {
	return []string{
		fmt.Sprintf("%s: diesel exhaust OK", v.id),
		fmt.Sprintf("%s: odometer=%gkm", v.id, v.odometerKm),
	}
}

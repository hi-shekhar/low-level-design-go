package lsp

import (
	"errors"
	"math"
)

var (
	ErrInvalidRange          = errors.New("range must be positive")
	ErrInvalidRechargeAmount = errors.New("recharge amount must be positive")
)

type ElectricVan struct {
	id            string
	model         string
	odometerKm    float64
	chargePercent float64
	maxRangeKm    float64
}

var (
	_ FleetVehicle = (*ElectricVan)(nil)
	_ Rechargeable = (*ElectricVan)(nil)
)

func NewElectricVan(
	id string,
	model string,
	initialOdometerKm float64,
	initialChargePercent float64,
	maxRangeKm float64,
) (*ElectricVan, error) {
	if maxRangeKm <= 0 {
		return nil, ErrInvalidRange
	}

	return &ElectricVan{
		id:            id,
		model:         model,
		odometerKm:    initialOdometerKm,
		chargePercent: clamp(initialChargePercent, 0, 100),
		maxRangeKm:    maxRangeKm,
	}, nil
}

func (v *ElectricVan) ID() string             { return v.id }
func (v *ElectricVan) Model() string          { return v.model }
func (v *ElectricVan) OdometerKm() float64    { return v.odometerKm }
func (v *ElectricVan) MaxRangeKm() float64    { return v.maxRangeKm }
func (v *ElectricVan) ChargePercent() float64 { return v.chargePercent }

func (v *ElectricVan) RecordTrip(distanceKm float64) error {
	if distanceKm <= 0 {
		return ErrInvalidTripDistance
	}
	v.odometerKm += distanceKm
	return nil
}

func (v *ElectricVan) Recharge(percent float64) (float64, error) {
	if percent <= 0 {
		return 0, ErrInvalidRechargeAmount
	}
	space := 100 - v.chargePercent
	added := math.Min(space, percent)
	v.chargePercent += added
	return added, nil
}

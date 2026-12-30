package isp

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrInvalidDistance       = errors.New("distance must be positive")
	ErrInvalidRechargeAmount = errors.New("recharge amount must be positive")
)

type ElectricVan struct {
	id            string
	model         string
	odometerKm    float64
	chargePercent float64
}

var (
	_ Drivable          = (*ElectricVan)(nil)
	_ Rechargeable      = (*ElectricVan)(nil)
	_ DiagnosticCapable = (*ElectricVan)(nil)
)

func NewElectricVan(id, model string, initialChargePercent float64) *ElectricVan {
	return &ElectricVan{
		id:            id,
		model:         model,
		chargePercent: clamp(initialChargePercent, 0, 100),
	}
}

func (v *ElectricVan) ID() string    { return v.id }
func (v *ElectricVan) Model() string { return v.model }

func (v *ElectricVan) Drive(distanceKm float64) error {
	if distanceKm <= 0 {
		return ErrInvalidDistance
	}
	v.odometerKm += distanceKm
	return nil
}

func (v *ElectricVan) Recharge(percent float64) (float64, error) {
	if percent <= 0 {
		return 0, ErrInvalidRechargeAmount
	}
	added := math.Min(100-v.chargePercent, percent)
	v.chargePercent += added
	return added, nil
}

func (v *ElectricVan) RunDiagnostics() []string {
	return []string{
		fmt.Sprintf("%s: BMS nominal", v.id),
		fmt.Sprintf("%s: charge=%g%%", v.id, v.chargePercent),
	}
}

func clamp(val, minVal, maxVal float64) float64 {
	return math.Min(math.Max(val, minVal), maxVal)
}

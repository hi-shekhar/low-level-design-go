package dip

import (
	"errors"
	"fmt"
)

var ErrFuelPriceNotFound = errors.New("no fuel price configured for vehicle")

type StaticFuelPriceProvider struct {
	prices map[string]float64
}

var _ FuelPriceProvider = (*StaticFuelPriceProvider)(nil)

func NewStaticFuelPriceProvider(pricesByVehicleID map[string]float64) *StaticFuelPriceProvider {
	prices := make(map[string]float64, len(pricesByVehicleID))
	for vehicleID, price := range pricesByVehicleID {
		prices[vehicleID] = price
	}
	return &StaticFuelPriceProvider{prices: prices}
}

func (p *StaticFuelPriceProvider) GetPricePerUnit(vehicleID string) (float64, error) {
	price, exists := p.prices[vehicleID]
	if !exists {
		return 0, fmt.Errorf("%w: %s", ErrFuelPriceNotFound, vehicleID)
	}
	return price, nil
}

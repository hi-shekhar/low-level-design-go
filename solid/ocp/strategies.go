package ocp

import (
	"errors"
	"math"
)

var (
	ErrInvalidPetrolRates   = errors.New("petrol rates must be positive")
	ErrInvalidElectricRates = errors.New("electric rates must be positive")
	ErrInvalidHydrogenRates = errors.New("hydrogen rates must be positive")
)

type PetrolStrategy struct {
	litersPer100Km, pricePerLiter float64
}

var _ FuelConsumptionStrategy = (*PetrolStrategy)(nil)

func NewPetrolStrategy(litersPer100Km, pricePerLiter float64) (*PetrolStrategy, error) {
	if !isPositiveRate(litersPer100Km) || !isPositiveRate(pricePerLiter) {
		return nil, ErrInvalidPetrolRates
	}
	return &PetrolStrategy{
		litersPer100Km: litersPer100Km,
		pricePerLiter:  pricePerLiter,
	}, nil
}

func (s *PetrolStrategy) FuelType() string { return "PETROL" }

func (s *PetrolStrategy) Unit() FuelUnit { return UnitLiters }

func (s *PetrolStrategy) CalculateConsumption(metrics TripMetrics) float64 {
	return (metrics.DistanceKm / 100) * s.litersPer100Km
}

func (s *PetrolStrategy) CalculateCost(unitsConsumed float64) float64 {
	return unitsConsumed * s.pricePerLiter
}

type ElectricStrategy struct {
	kwhPer100Km float64
	pricePerKwh float64
}

var _ FuelConsumptionStrategy = (*ElectricStrategy)(nil)

func NewElectricStrategy(kwhPer100Km, pricePerKwh float64) (*ElectricStrategy, error) {
	if !isPositiveRate(kwhPer100Km) || !isPositiveRate(pricePerKwh) {
		return nil, ErrInvalidElectricRates
	}
	return &ElectricStrategy{
		kwhPer100Km: kwhPer100Km,
		pricePerKwh: pricePerKwh,
	}, nil
}

func (s *ElectricStrategy) FuelType() string { return "ELECTRIC" }

func (s *ElectricStrategy) Unit() FuelUnit { return UnitKilowattHours }

func (s *ElectricStrategy) CalculateConsumption(metrics TripMetrics) float64 {
	return (metrics.DistanceKm / 100) * s.kwhPer100Km
}

func (s *ElectricStrategy) CalculateCost(unitsConsumed float64) float64 {
	return unitsConsumed * s.pricePerKwh
}

type HydrogenStrategy struct {
	kgPer100Km float64
	pricePerKg float64
}

var _ FuelConsumptionStrategy = (*HydrogenStrategy)(nil)

func NewHydrogenStrategy(kgPer100Km, pricePerKg float64) (*HydrogenStrategy, error) {
	if !isPositiveRate(kgPer100Km) || !isPositiveRate(pricePerKg) {
		return nil, ErrInvalidHydrogenRates
	}
	return &HydrogenStrategy{
		kgPer100Km: kgPer100Km,
		pricePerKg: pricePerKg,
	}, nil
}

func (s *HydrogenStrategy) FuelType() string { return "HYDROGEN" }

func (s *HydrogenStrategy) Unit() FuelUnit { return UnitKilograms }

func (s *HydrogenStrategy) CalculateConsumption(metrics TripMetrics) float64 {
	return (metrics.DistanceKm / 100) * s.kgPer100Km
}

func (s *HydrogenStrategy) CalculateCost(unitsConsumed float64) float64 {
	return unitsConsumed * s.pricePerKg
}

func isPositiveRate(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

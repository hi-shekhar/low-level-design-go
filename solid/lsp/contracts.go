package lsp

// FleetVehicle defines the base behavioral contract shared by every vehicle in the fleet.
type FleetVehicle interface {
	ID() string
	Model() string
	OdometerKm() float64
	MaxRangeKm() float64
	RecordTrip(distanceKm float64) error
}

// Refuelable defines energy replenishment for liquid-fuel vehicles.
type Refuelable interface {
	FuelLevelLiters() float64
	TankCapacityLiters() float64
	// Refuel adds fuel up to tank capacity and returns the actual liters added.
	Refuel(liters float64) (float64, error)
}

// Rechargeable defines energy replenishment for battery-electric vehicles.
type Rechargeable interface {
	ChargePercent() float64
	// Recharge adds charge up to 100% and returns the actual percentage points added.
	Recharge(percent float64) (float64, error)
}

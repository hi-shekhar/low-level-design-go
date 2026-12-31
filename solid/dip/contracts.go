package dip

type TripDispatchRequest struct {
	TripID          string
	VehicleID       string
	DistanceKm      float64
	FuelUnitsNeeded float64
}

type FuelPriceProvider interface {
	GetPricePerUnit(vehicleID string) (float64, error)
}

type TripDispatchRecord struct {
	TripID          string
	VehicleID       string
	DistanceKm      float64
	FuelUnitsNeeded float64
	EstimatedCost   float64
}

type TripLedger interface {
	Record(entry TripDispatchRecord) error
	ListAll() []TripDispatchRecord
}

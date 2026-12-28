package lsp

import "fmt"

// RefuelableFleetVehicle composes both contracts so TopUpFuelFleet
// can read v.ID() and call v.Refuel() without type assertions.
type RefuelableFleetVehicle interface {
	FleetVehicle
	Refuelable
}

// RunFleetShift runs a shift across any mix of FleetVehicle implementations.
func RunFleetShift(vehicles []FleetVehicle, distanceKm float64) error {
	for _, v := range vehicles {
		if err := v.RecordTrip(distanceKm); err != nil {
			return fmt.Errorf("vehicle %s shift: %w", v.ID(), err)
		}
	}
	return nil
}

// TopUpFuelFleet refuels each vehicle and returns a map of vehicle ID to liters added.
func TopUpFuelFleet(vehicles []RefuelableFleetVehicle, liters float64) (map[string]float64, error) {
	results := make(map[string]float64, len(vehicles))

	for _, v := range vehicles {
		added, err := v.Refuel(liters)
		if err != nil {
			return nil, fmt.Errorf("refuel vehicle %s: %w", v.ID(), err)
		}

		results[v.ID()] = added

	}
	return results, nil
}

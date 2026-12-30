package isp

import "fmt"

// DispatchRoutes runs a route across any slice of Drivable assets.
func DispatchRoutes(vehicles []Drivable, distanceKm float64) error {
	for _, vehicle := range vehicles {
		if err := vehicle.Drive(distanceKm); err != nil {
			return fmt.Errorf("dispatch vehicle %s: %w", vehicle.ID(), err)
		}
	}
	return nil
}

// RefuelAtPump refuels each Refuelable asset and maps asset ID to liters added.
func RefuelAtPump(stations []Refuelable, liters float64) (map[string]float64, error) {
	report := make(map[string]float64, len(stations))
	for _, vehicle := range stations {
		added, err := vehicle.Refuel(liters)
		if err != nil {
			return nil, fmt.Errorf("refuel vehicle %s: %w", vehicle.ID(), err)
		}
		report[vehicle.ID()] = added
	}
	return report, nil
}

// ChargeAtDock recharges each Rechargeable asset and maps asset ID to percentage added.
func ChargeAtDock(docks []Rechargeable, percent float64) (map[string]float64, error) {
	report := make(map[string]float64, len(docks))
	for _, vehicle := range docks {
		added, err := vehicle.Recharge(percent)
		if err != nil {
			return nil, fmt.Errorf("charge vehicle %s: %w", vehicle.ID(), err)
		}
		report[vehicle.ID()] = added
	}
	return report, nil
}

// InspectFleet flattens diagnostic messages from all DiagnosticCapable units.
func InspectFleet(units []DiagnosticCapable) []string {
	var messages []string
	for _, unit := range units {
		messages = append(messages, unit.RunDiagnostics()...)
	}
	return messages
}

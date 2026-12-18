package srp

import "fmt"

const DefaultServiceIntervalKm float64 = 10000

// ============================================================================
// ACTOR: GARAGE / MAINTENANCE TEAM
// Changes ONLY when mechanical inspection or safety rules change.
// ============================================================================

// MaintenanceService orchestrates vehicle inspection intervals and garage scheduling.
type MaintenanceService struct {
	vehicleRepo       VehicleRepository
	serviceIntervalKm float64
}

// NewMaintenanceService constructs a MaintenanceService.
// If serviceIntervalKm <= 0, it falls back to DefaultServiceIntervalKm (10,000 km).
func NewMaintenanceService(vehicleRepo VehicleRepository, serviceIntervalKm float64) *MaintenanceService {
	if !finite(serviceIntervalKm) || serviceIntervalKm <= 0 {
		serviceIntervalKm = DefaultServiceIntervalKm
	}

	return &MaintenanceService{
		vehicleRepo:       vehicleRepo,
		serviceIntervalKm: serviceIntervalKm,
	}
}

// IsServiceDue checks whether the vehicle has reached or exceeded its service interval.
func (s *MaintenanceService) IsServiceDue(vehicle *Vehicle) bool {
	if vehicle == nil {
		return false
	}

	return (vehicle.OdometerKm() - vehicle.LastServiceOdometerKm()) >= s.serviceIntervalKm
}

// ScheduleMaintenance transitions a vehicle into maintenance and persists the updated state.
func (s *MaintenanceService) ScheduleMaintenance(vehicleID string) (*Vehicle, error) {
	vehicle, err := s.vehicleRepo.FindByID(vehicleID)
	if err != nil {
		return nil, fmt.Errorf("schedule maintenance: %w", err)
	}

	// Vehicle enforces its own invariant (returns ErrInvalidStateChange if StatusInTransit).
	if err := vehicle.SendToMaintenance(); err != nil {
		return nil, fmt.Errorf("schedule maintenance for %s: %w", vehicleID, err)
	}

	if err := s.vehicleRepo.Save(vehicle); err != nil {
		return nil, fmt.Errorf("save vehicle %s: %w", vehicleID, err)
	}

	return vehicle, nil
}

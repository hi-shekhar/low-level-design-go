package srp

import (
	"errors"
	"fmt"
	"time"
)

var ErrDriverUnavailable = errors.New("driver is unavailable")

// AssignmentResult represents the outcome of assigning a driver to a vehicle.
type AssignmentResult struct {
	VehicleID  string
	DriverID   string
	AssignedAt time.Time
}

// ============================================================================
// ACTOR: FLEET OPERATIONS / DISPATCH
// Changes ONLY when driver assignment or shift eligibility rules change.
// ============================================================================

// DispatchService orchestrates assigning available drivers to available vehicles.
type DispatchService struct {
	vehicleRepo VehicleRepository
	driverRepo  DriverRepository
}

// NewDispatchService constructs a DispatchService with its required repositories.
func NewDispatchService(vehicleRepo VehicleRepository, driverRepo DriverRepository) *DispatchService {
	return &DispatchService{
		vehicleRepo: vehicleRepo,
		driverRepo:  driverRepo,
	}
}

// AssignDriver validates availability, transitions vehicle and driver states, and persists both.
func (s *DispatchService) AssignDriver(vehicleID, driverID string) (AssignmentResult, error) {
	driver, err := s.driverRepo.FindByID(driverID)
	if err != nil {
		return AssignmentResult{}, fmt.Errorf("assign driver: %w", err)
	}

	if !driver.IsAvailable() {
		return AssignmentResult{}, fmt.Errorf("%w: driver %s", ErrDriverUnavailable, driverID)
	}

	vehicle, err := s.vehicleRepo.FindByID(vehicleID)
	if err != nil {
		return AssignmentResult{}, fmt.Errorf("assign driver: %w", err)
	}

	// Vehicle protects its own state invariant (returns ErrInvalidStateChange if not AVAILABLE).
	if err := vehicle.MarkInTransit(); err != nil {
		return AssignmentResult{}, fmt.Errorf("assign driver to %s: %w", vehicleID, err)
	}

	if err := driver.AssignToTrip(); err != nil {
		return AssignmentResult{}, fmt.Errorf("assign driver %s: %w", driverID, err)
	}

	if err := s.vehicleRepo.Save(vehicle); err != nil {
		return AssignmentResult{}, fmt.Errorf("save vehicle %s: %w", vehicleID, err)
	}
	if err := s.driverRepo.Save(driver); err != nil {
		return AssignmentResult{}, fmt.Errorf("save driver %s: %w", driverID, err)
	}

	return AssignmentResult{
		VehicleID:  vehicle.ID,
		DriverID:   driver.ID,
		AssignedAt: time.Now(),
	}, nil
}

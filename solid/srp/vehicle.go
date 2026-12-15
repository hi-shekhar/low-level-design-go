package srp

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

var (
	ErrEmptyVehicleID       = errors.New("vehicle id is required")
	ErrEmptyLicensePlate    = errors.New("license plate is required")
	ErrInvalidPurchasePrice = errors.New("purchase price must be positive")
	ErrNegativeOdometer     = errors.New("odometer values cannot be negative")
	ErrInvalidOdometerOrder = errors.New("current odometer cannot be less than last service odometer")
	ErrInvalidStateChange   = errors.New("invalid vehicle state transition")
	ErrInvalidTripDistance  = errors.New("trip distance must be greater than zero")
	ErrVehicleNotFound      = errors.New("vehicle not found")
	ErrInvalidVehicleStatus = errors.New("invalid vehicle status")
)

type VehicleStatus string

const (
	StatusAvailable     VehicleStatus = "AVAILABLE"
	StatusInTransit     VehicleStatus = "IN_TRANSIT"
	StatusInMaintenance VehicleStatus = "IN_MAINTENANCE"
)

// VehicleRepository defines persistence operations for vehicles.
type VehicleRepository interface {
	FindByID(id string) (*Vehicle, error)
	Save(vehicle *Vehicle) error
}

// Vehicle represents the core driver entity.
type VehicleParams struct {
	ID, LicensePlate, Model string
	PurchasePrice           int64
	OdometerKm              float64
	LastServiceOdometerKm   float64
	Status                  VehicleStatus
}

type Vehicle struct {
	ID, LicensePlate, Model           string
	PurchasePrice                     int64
	odometerKm, lastServiceOdometerKm float64
	status                            VehicleStatus
}

func cloneVehicle(v *Vehicle) *Vehicle {
	clone := *v
	return &clone
}

func finite(n float64) bool {
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}

func isValidVehicleStatus(status VehicleStatus) bool {
	switch status {
	case StatusAvailable, StatusInTransit, StatusInMaintenance:
		return true
	default:
		return false
	}
}

// NewVehicle is the constructor function that validates invariants before creating a Vehicle.
func NewVehicle(v VehicleParams) (*Vehicle, error) {
	if strings.TrimSpace(v.ID) == "" {
		return nil, ErrEmptyVehicleID
	}
	if strings.TrimSpace(v.LicensePlate) == "" {
		return nil, ErrEmptyLicensePlate
	}
	if v.PurchasePrice <= 0 {
		return nil, ErrInvalidPurchasePrice
	}
	if !finite(v.OdometerKm) || !finite(v.LastServiceOdometerKm) || v.OdometerKm < 0 || v.LastServiceOdometerKm < 0 {
		return nil, ErrNegativeOdometer
	}
	if v.OdometerKm < v.LastServiceOdometerKm {
		return nil, ErrInvalidOdometerOrder
	}

	if v.Status == "" {
		v.Status = StatusAvailable
	}

	if !isValidVehicleStatus(v.Status) {
		return nil, ErrInvalidVehicleStatus
	}

	return &Vehicle{
		ID:                    strings.TrimSpace(v.ID),
		LicensePlate:          strings.TrimSpace(v.LicensePlate),
		Model:                 strings.TrimSpace(v.Model),
		PurchasePrice:         v.PurchasePrice,
		odometerKm:            v.OdometerKm,
		lastServiceOdometerKm: v.LastServiceOdometerKm,
		status:                v.Status,
	}, nil
}

func (v *Vehicle) OdometerKm() float64 {
	return v.odometerKm
}

func (v *Vehicle) LastServiceOdometerKm() float64 {
	return v.lastServiceOdometerKm
}

func (v *Vehicle) Status() VehicleStatus {
	return v.status
}

// Transitions vehicle from AVAILABLE to IN_TRANSIT.
func (v *Vehicle) MarkInTransit() error {
	if v.status != StatusAvailable {
		return fmt.Errorf("%w: vehicle %s is %s, cannot mark as IN_TRANSIT", ErrInvalidStateChange, v.LicensePlate, v.status)
	}

	v.status = StatusInTransit

	return nil
}

// Transitions vehicle from IN_TRANSIT to AVAILABLE
func (v *Vehicle) MarkAvailable() error {
	if v.status == StatusInMaintenance {
		return fmt.Errorf("%w: vehicle %s is in maintenance; use RecordService() instead", ErrInvalidStateChange, v.LicensePlate)
	}

	v.status = StatusAvailable

	return nil
}

// Transitions vehicle to IN_MAINTENANCE.
func (v *Vehicle) SendToMaintenance() error {
	if v.status == StatusInTransit {
		return fmt.Errorf("%w: cannot send vehicle %s to maintenance while IN_TRANSIT", ErrInvalidStateChange, v.LicensePlate)
	}

	v.status = StatusInMaintenance

	return nil
}

// Mechanic services the truck _lastServiceOdometerKm, and returns vehicle to AVAILABLE.
func (v *Vehicle) RecordService(currentOdometerKm float64) error {
	if v.status != StatusInMaintenance {
		return ErrInvalidStateChange
	}

	if !finite(currentOdometerKm) || currentOdometerKm < 0 {
		return ErrNegativeOdometer
	}

	if currentOdometerKm < v.odometerKm {
		return ErrInvalidOdometerOrder
	}

	v.odometerKm = currentOdometerKm
	v.lastServiceOdometerKm = currentOdometerKm
	v.status = StatusAvailable

	return nil
}

// Completes an active trip, adds driven distance, and returns vehicle to AVAILABLE.
func (v *Vehicle) RecordTrip(distanceKm float64) error {
	if v.status != StatusInTransit {
		return fmt.Errorf("%w: cannot record trip while status is %s", ErrInvalidStateChange, v.status)
	}

	if !finite(distanceKm) || distanceKm <= 0 || !finite(v.odometerKm+distanceKm) {
		return ErrInvalidTripDistance
	}

	v.odometerKm += distanceKm
	v.status = StatusAvailable

	return nil
}

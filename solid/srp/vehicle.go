package srp

import (
	"errors"
	"fmt"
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
)

type VehicleStatus string

const (
	StatusAvailable     VehicleStatus = "AVAILABLE"
	StatusInTransit     VehicleStatus = "IN_TRANSIT"
	StatusInMaintenance VehicleStatus = "IN_MAINTENANCE"
)

type VehicleRepository interface {
	FindByID(id string) (*Vehicle, error)
	Save(vehicle *Vehicle) error
}

type VehicleParams struct {
	ID                    string
	LicensePlate          string
	Model                 string
	PurchasePrice         float64
	OdometerKm            float64
	LastServiceOdometerKm float64
	Status                VehicleStatus
}

type Vehicle struct {
	ID                    string
	LicensePlate          string
	Model                 string
	PurchasePrice         float64
	odometerKm            float64
	lastServiceOdometerKm float64
	status                VehicleStatus
}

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
	if v.OdometerKm < 0 || v.LastServiceOdometerKm < 0 {
		return nil, ErrNegativeOdometer
	}
	if v.OdometerKm < v.LastServiceOdometerKm {
		return nil, ErrInvalidOdometerOrder
	}

	status := v.Status
	if status == "" {
		status = StatusAvailable
	}

	return &Vehicle{
		ID:                    strings.TrimSpace(v.ID),
		LicensePlate:          strings.TrimSpace(v.LicensePlate),
		Model:                 strings.TrimSpace(v.Model),
		PurchasePrice:         v.PurchasePrice,
		odometerKm:            v.OdometerKm,
		lastServiceOdometerKm: v.LastServiceOdometerKm,
		status:                status,
	}, nil
}

func (v *Vehicle) OdometerKm() float64            { return v.odometerKm }
func (v *Vehicle) LastServiceOdometerKm() float64 { return v.lastServiceOdometerKm }
func (v *Vehicle) Status() VehicleStatus          { return v.status }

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
	if distanceKm <= 0 {
		return ErrInvalidTripDistance
	}
	v.odometerKm += distanceKm
	v.status = StatusAvailable
	return nil
}

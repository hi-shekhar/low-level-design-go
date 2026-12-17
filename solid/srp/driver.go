package srp

import (
	"errors"
	"strings"
)

var (
	ErrEmptyDriverID   = errors.New("driver id is required")
	ErrEmptyDriverName = errors.New("driver name is required")
	ErrDriverNotFound  = errors.New("driver not found")
)

// LicenseClass represents a typed enum in Go using string constants.
type LicenseClass string

const (
	LicenseLight LicenseClass = "LIGHT"
	LicenseHeavy LicenseClass = "HEAVY"
)

// DriverRepository defines persistence operations for drivers.
// Defined alongside the domain entity so infrastructure depends on domain, not vice versa.
type DriverRepository interface {
	FindByID(id string) (*Driver, error)
	Save(driver *Driver) error
}

// Driver represents the core driver entity.
// Exported fields (ID, Name, LicenseClass) are readable directly;
// unexported field (available) is protected via methods.
type Driver struct {
	ID           string
	Name         string
	LicenseClass LicenseClass
	available    bool
}

// NewDriver is the constructor function that validates invariants before creating a Driver.
func NewDriver(id string, name string, licenseClass LicenseClass, isAvailable bool) (*Driver, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrEmptyDriverID
	}

	if strings.TrimSpace(name) == "" {
		return nil, ErrEmptyDriverName
	}

	return &Driver{
		ID:           strings.TrimSpace(id),
		Name:         strings.TrimSpace(name),
		LicenseClass: licenseClass,
		available:    isAvailable,
	}, nil
}

// IsAvailable is the getter for the unexported available field.
func (d *Driver) IsAvailable() bool {
	return d.available
}

// AssignToTrip marks the driver as unavailable for other trips.
func (d *Driver) AssignToTrip() {
	d.available = false
}

// ReleaseFromTrip marks the driver as available again.
func (d *Driver) ReleaseFromTrip() {
	d.available = true
}

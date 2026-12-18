package srp

import "sync"

// ============================================================================
// ACTOR: INFRASTRUCTURE / DB TEAM
// Changes ONLY when vehicle database management is needed.
// ============================================================================

func cloneVehicle(v *Vehicle) *Vehicle {
	clone := v
	return clone
}

// InMemoryVehicleRepository is a thread-safe in-memory implementation of VehicleRepository.
type InMemoryVehicleRepository struct {
	mu    sync.RWMutex
	store map[string]*Vehicle
}

// Compile-time check ensuring *InMemoryVehicleRepository implements VehicleRepository
var _ VehicleRepository = (*InMemoryVehicleRepository)(nil)

// NewInMemoryVehicleRepository initializes the underlying map so it's ready for writes.
func NewInMemoryVehicleRepository() *InMemoryVehicleRepository {
	return &InMemoryVehicleRepository{
		store: make(map[string]*Vehicle),
	}
}

// FindByID retrieves a Vehicle by ID, returning ErrVehicleNotFound if absent.
func (r *InMemoryVehicleRepository) FindByID(id string) (*Vehicle, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	vehicle, exists := r.store[id]

	if !exists {
		return nil, ErrVehicleNotFound
	}

	return cloneVehicle(vehicle), nil
}

// Save inserts or updates a Vehicle in the in memory store.
func (r *InMemoryVehicleRepository) Save(vehicle *Vehicle) error {
	if vehicle == nil {
		return ErrNilVehicle
	}

	if vehicle.ID == "" {
		return ErrEmptyVehicleID
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[vehicle.ID] = cloneVehicle(vehicle)

	return nil
}

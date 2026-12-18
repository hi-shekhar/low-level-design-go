package srp

import "sync"

// ============================================================================
// ACTOR: INFRASTRUCTURE / DB TEAM
// Changes ONLY when driver storage management changes.
// ============================================================================

// InMemoryDriverRepository is a thread-safe in-memory implementation of DriverRepository.
// Mutex fixes this by allowing only one goroutine to access the data at a time. It’s ideal for read and write safety.
// RWMutex handles a specific case: when reads are more common than writes. It allows multiple readers simultaneously but locks fully for writes, improving efficiency in read-heavy scenarios.
type InMemoryDriverRepository struct {
	mu    sync.RWMutex
	store map[string]*Driver
}

func cloneDriver(d *Driver) *Driver {
	clone := *d
	return &clone
}

// Compile-time check ensuring *InMemoryDriverRepository implements DriverRepository.
var _ DriverRepository = (*InMemoryDriverRepository)(nil)

// NewInMemoryDriverRepository initializes the underlying map so it's ready for writes.
func NewInMemoryDriverRepository() *InMemoryDriverRepository {
	return &InMemoryDriverRepository{
		store: make(map[string]*Driver),
	}
}

// FindByID retrieves a Driver by ID, returning ErrDriverNotFound if absent.
func (r *InMemoryDriverRepository) FindByID(id string) (*Driver, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	driver, exists := r.store[id]

	if !exists {
		return nil, ErrDriverNotFound
	}
	return cloneDriver(driver), nil
}

// Save inserts or updates a Driver in the in memory store.
func (r *InMemoryDriverRepository) Save(driver *Driver) error {
	if driver == nil {
		return ErrEmptyDriverID
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[driver.ID] = cloneDriver(driver)
	return nil
}

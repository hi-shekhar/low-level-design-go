package isp

// Identifiable exposes read-only identity metadata across fleet assets.
type Identifiable interface {
	ID() string
	Model() string
}

// Drivable represents assets that can execute road trips.
type Drivable interface {
	Identifiable
	Drive(distanceKm float64) error
}

// Refuelable represents liquid fuel assets.
type Refuelable interface {
	Identifiable
	Refuel(liters float64) (float64, error)
}

// Rechargeable represents battery electric assets.
type Rechargeable interface {
	Identifiable
	Recharge(percent float64) (float64, error)
}

// DiagnosticCapable represents assets that expose onboard fault/health codes.
type DiagnosticCapable interface {
	Identifiable
	RunDiagnostics() []string
}

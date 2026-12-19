# Single Responsibility Principle (SRP) — Fleet Management Example

> **"A module should be responsible to one, and only one, actor."** — _Robert C. Martin_

## The Problem (What SRP Is _Not_)

SRP does **not** mean _"a struct should only have one method."_  
It means a type or file should only have **one reason to change**—tied to a single business stakeholder (actor).

In a naive fleet system, developers often create a single `VehicleManager` "God Struct" that handles dispatch, garage repairs, tax depreciation, and database queries. When the Accounting team changes depreciation rules, they risk breaking Dispatch logic.

---

## Architecture & Actors

This package separates a **Fleet Management System** by the **four distinct teams (actors)** who request changes:

```text
                    ┌─────────────────────────┐
                    │     Domain Entities     │
                    │  (Vehicle, Driver)      │
                    └───────────▲─────────────┘
                                │
       ┌────────────────────────┼────────────────────────┐
       │                        │                        │
┌──────┴───────┐         ┌──────┴───────┐         ┌──────┴───────┐
│   Dispatch   │         │ Maintenance  │         │   Finance    │
│   Service    │         │   Service    │         │   Service    │
└──────┬───────┘         └──────┬───────┘         └──────────────┘
       │                        │                  Actor: Accounting
       ▼                        ▼                  (Pure calculations)
┌───────────────────────────────────────┐
│  In-Memory Vehicle & Driver Repos     │
└───────────────────────────────────────┘
 Actor: Database / Infrastructure Team
```

| File                                             | Actor (Who Requests Changes?) | Single Responsibility                                                       |
| ------------------------------------------------ | ----------------------------- | --------------------------------------------------------------------------- |
| `vehicle.go` & `driver.go`                       | **Core Domain Rules**         | Holds entity state, enforces invariants, and defines repository interfaces. |
| `dispatch_service.go`                            | **Fleet Operations**          | Assigns available drivers to available vehicles.                            |
| `maintenance_service.go`                         | **Garage / Mechanics**        | Tracks service intervals and schedules vehicle repairs.                     |
| `fleet_finance_service.go`                       | **Accounting / Finance**      | Calculates straight-line depreciation and fuel cost per km.                 |
| `vehicle_repository.go` & `driver_repository.go` | **Database / Infra Team**     | Thread-safe in-memory storage using `sync.RWMutex` and defensive cloning.   |

---

## Package Structure

Following idiomatic Go conventions, related types share a single flat package (`package srp`) rather than deep Java/Node-style sub-folders (`domain/`, `services/`, `repositories/`):

```text
solid/srp/
├── README.md
├── cmd/
│   └── main.go                    # Runnable end-to-end fleet lifecycle demo
├── driver.go                      # Driver entity, invariants & DriverRepository interface
├── vehicle.go                     # Vehicle entity, state machine & VehicleRepository interface
├── driver_repository.go           # Thread-safe in-memory DriverRepository
├── vehicle_repository.go          # Thread-safe in-memory VehicleRepository
├── dispatch_service.go            # Actor: Fleet Operations
├── maintenance_service.go         # Actor: Garage / Maintenance
├── fleet_finance_service.go       # Actor: Accounting / Finance
└── srp_test.go                    # End-to-end & domain invariant unit tests

```

---

## How to Run

**Run the lifecycle demo:**

```bash
go run ./solid/srp/cmd/main.go

```

**Run unit tests with the race detector:**

```bash
go test -v -race ./solid/srp/...

```

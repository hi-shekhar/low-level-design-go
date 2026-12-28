# Liskov Substitution Principle (LSP) — Fleet Vehicles Example

> **"Let $\phi(x)$ be a property provable about objects $x$ of type $T$. Then $\phi(y)$ should be true for objects $y$ of type $S$ where $S$ is a subtype of $T$."** — _Barbara Liskov & Jeannette Wing_

## In Simple Words

If a contract or invariant holds for every `FleetVehicle` ($T$), it must also hold for every specific vehicle, like `DieselTruck` or `ElectricVan` ($S$). You should be able to substitute $S$ anywhere $T$ is expected without breaking caller assumptions.

- **$\phi(x)$ (the property/contract):** A guarantee callers rely on (for example, `RecordTrip(distanceKm)` advances the odometer on valid input and returns a sentinel error without mutating state on invalid input).
- **$T$ (the base type):** The contract callers depend on (`FleetVehicle`).
- **$S$ (the subtype):** A concrete implementation (`DieselTruck`, `ElectricVan`).

## The Problem

A naive fleet hierarchy forces every vehicle to support fuel-tank operations:

- Putting `Refuel()` on a base `FleetVehicle` interface forces `ElectricVan` to return errors for unsupported operations or silently no-op.
- Callers end up writing type assertions (`switch v.(type)`) or ignoring errors around operations that should be substitutable by contract.

Instead of returning unsupported errors, this package splits capability interfaces (`contracts.go`) with compile-time interface checks and enforces consistent behavioral invariants (capacity clamping, atomic failure on invalid inputs) across every implementation.

---

## Architecture

```text
                ┌───────────────────────────────┐
                │     operations.go (Callers)   │
                │  RunFleetShift, TopUpFuelFleet│
                └───────┬───────────────┬───────┘
                        │               │
         ┌──────────────▼─┐     ┌────────▼──────────────┐
         │  FleetVehicle  │     │ Refuelable /          │
         │  (Contract)    │     │ Rechargeable          │
         └───────▲────────┘     └───────▲───────▲───────┘
                 │                      │       │
        ┌────────┴────────┐    ┌────────┴──┐ ┌──┴──────────┐
        │   DieselTruck   │    │DieselTruck│ │ ElectricVan │
        └─────────────────┘    └───────────┘ └─────────────┘
```

| File              | Responsibility                                                                                     |
| ----------------- | -------------------------------------------------------------------------------------------------- |
| `contracts.go`    | Defines `FleetVehicle`, `Refuelable`, and `Rechargeable` interfaces plus sentinel errors.          |
| `diesel_truck.go` | Implements `FleetVehicle` and `Refuelable` with clamping, trip invariants, and interface guards.   |
| `electric_van.go` | Implements `FleetVehicle` and `Rechargeable` with charge-percentage clamping and interface guards. |
| `operations.go`   | Substitutable batch operations (`RunFleetShift`, `TopUpFuelFleet`) with zero type assertions.      |
| `cmd/main.go`     | Runnable lifecycle demo exercising substitutability across mixed fleet vehicles.                   |
| `lsp_test.go`     | Black-box tests (`package lsp_test`) covering substitutability, clamping, and error wrapping.      |

---

## Folder Structure

```text
lsp/
├── README.md
├── cmd/
│   └── main.go
├── contracts.go
├── diesel_truck.go
├── electric_van.go
├── lsp_test.go
└── operations.go

```

---

## How to Run

```bash
go run ./solid/lsp/cmd/main.go
go test -v -race ./solid/lsp/...

```

---

## LSP vs. ISP

- **ISP (interface shape):** Keeps `ElectricVan` from being forced to implement `Refuelable`.
- **LSP (behavioral contract):** Ensures every subtype in `RunFleetShift` upholds preconditions, postconditions, and non-mutating error behavior.

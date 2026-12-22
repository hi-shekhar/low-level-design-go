# Open/Closed Principle (OCP) — Fleet Fuel Costing Example

> **"Software entities (classes, modules, functions, etc.) should be open for extension, but closed for modification."** — _Bertrand Meyer_

## The Problem

A naive fuel/energy calculator branches on fuel type (`if/else` or `switch`):

- Every new powertrain (`Diesel`, `Electric`, `Hydrogen`, `LPG`) forces edits to the core calculation logic.
- Pricing and consumption rules leak into the caller, increasing regression risk across existing fleet types.

Instead of modifying `TripCostCalculator`, this package introduces a `FuelConsumptionStrategy` interface so new powertrains can be added as separate implementations.

---

## Architecture

```text
                ┌───────────────────────────────┐
                │      TripCostCalculator       │
                │  (Closed for modification)    │
                └──────────────┬────────────────┘
                               │ depends on
                               ▼
                ┌───────────────────────────────┐
                │   FuelConsumptionStrategy     │
                │  (Extension point / contract) │
                └──────────────▲────────────────┘
                               │ implemented by
         ┌─────────────────────┼─────────────────────┐
         │                     │                     │
┌────────┴────────┐   ┌────────┴────────┐   ┌────────┴────────┐
│ PetrolStrategy  │   │ ElectricStrategy│   │HydrogenStrategy │
└─────────────────┘   └─────────────────┘   └─────────────────┘
```

| File            | Responsibility                                                                                                                                         |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `trip_cost.go`  | Defines `TripMetrics`, `FuelUnit`, `FuelConsumptionStrategy`, `TripCostReport`, sentinel errors, and `TripCostCalculator` (validation, tax, rounding). |
| `strategies.go` | Concrete strategies (`PetrolStrategy`, `ElectricStrategy`, `HydrogenStrategy`) with constructors, sentinel errors, and compile-time interface checks.  |
| `cmd/main.go`   | Runnable demo evaluating multiple strategies against the same trip without modifying `TripCostCalculator`.                                             |
| `ocp_test.go`   | Black-box tests (`package ocp_test`) covering calculations, validation, and extending via a custom `lpgStrategy`.                                      |

---

## Folder Structure

```text
ocp/
├── README.md
├── cmd/
│   └── main.go
├── ocp_test.go
├── strategies.go
└── trip_cost.go

```

---

## How to Run

```bash
go run ./solid/ocp/cmd/main.go
go test -v -race ./solid/ocp/...

```

---

## OCP vs. Strategy Pattern

- **OCP (the goal):** Keep `TripCostCalculator` untouched when introducing new fuel types.
- **Strategy (the mechanism):** Encapsulate each powertrain's consumption and pricing math behind a shared interface.

# Dependency Inversion Principle (DIP) — Fleet Dispatch Example

> **"High-level modules should not import anything from low-level modules. Both should depend on abstractions (e.g., interfaces)."** — _Robert C. Martin_

## The Problem

A tightly coupled dispatch service hardcodes infrastructure details inside business logic:

- Instantiating HTTP pricing clients, SQL repositories, or file writers inside `DispatchService` forces edits to dispatch rules whenever storage or pricing changes.
- Unit testing requires live network/DB setup or mocks of concrete structs instead of small interfaces and doubles.

Instead of depending on concrete adapters, this package defines abstractions (`contracts.go`), keeps policy in `dispatch_service.go`, and wires low-level implementations at the composition root (`cmd/main.go`).

---

## Architecture

```text
                      ┌───────────────────────────────┐
                      │      cmd/main.go (Wiring)     │
                      └───────┬───────────────┬───────┘
                              │               │
                 ┌────────────▼──┐     ┌──────▼────────┐
                 │DispatchService│     │   Adapters    │
                 │ (High-level)  │     │  (Low-level)  │
                 └───────┬───────┘     └──────▲────────┘
                         │                    │
                         ▼                    │
                 ┌──────────────────────────────┴┐
                 │         contracts.go          │
                 │ FuelPriceProvider · TripLedger│
                 └───────────────────────────────┘

```

| File                            | Responsibility                                                                                   |
| ------------------------------- | ------------------------------------------------------------------------------------------------ |
| `contracts.go`                  | Defines `FuelPriceProvider`, `TripLedger`, trip request/record types, and sentinel errors.       |
| `dispatch_service.go`           | High-level dispatch policy: validation, cost estimation, rounding, and ledger recording.         |
| `static_fuel_price_provider.go` | Low-level `FuelPriceProvider` adapter backed by a vehicle-to-price map with compile-time guard.  |
| `in_memory_trip_ledger.go`      | Low-level `TripLedger` adapter storing records with defensive copies and compile-time guard.     |
| `cmd/main.go`                   | Composition root wiring adapters into `DispatchService` and running a sample dispatch flow.      |
| `dip_test.go`                   | Black-box tests (`package dip_test`) covering injected adapters, doubles, and atomic validation. |

---

## Folder Structure

```text
dip/
├── README.md
├── cmd/
│   └── main.go
├── contracts.go
├── dip_test.go
├── dispatch_service.go
├── in_memory_trip_ledger.go
└── static_fuel_price_provider.go

```

---

## How to Run

```bash
go run ./solid/dip/cmd/main.go
go test -v -race ./solid/dip/...

```

---

## DIP vs. DI

- **DIP (boundary rule):** High-level policy owns the abstractions (`contracts.go`) so low-level adapters point inward.
- **DI (wiring mechanism):** Passing concrete adapters into `NewDispatchService(...)` at the composition root (`cmd/main.go`).

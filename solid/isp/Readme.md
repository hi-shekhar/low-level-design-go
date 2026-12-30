# Interface Segregation Principle (ISP) — Fleet Clients Example

> **"Clients should not be forced to depend upon interfaces that they do not use."** — _Robert C. Martin_

## The Problem

A fat fleet interface forces unrelated capabilities onto every vehicle and client:

- Putting `Drive()`, `Refuel()`, `Recharge()`, and `RunDiagnostics()` on one interface forces `ElectricVan` to fake/error on refueling or `ServiceTruck` to depend on charging docks.
- Callers end up coupled to methods they never invoke, widening mock surfaces and blast radius on edits.

Instead of a monolithic interface, this package splits narrow capability contracts (`contracts.go`) with compile-time interface checks and wires each client (`operations.go`) strictly to the role it needs.

---

## Architecture

```text
                ┌───────────────────────────────────────────────┐
                │            operations.go (Clients)            │
                │ DispatchRoutes · RefuelAtPump · ChargeAtDock  │
                └───────┬───────────────┬───────────────┬───────┘
                        │               │               │
                 ┌──────▼──────┐ ┌───────▼──────┐ ┌───────▼──────┐
                 │  Drivable   │ │  Refuelable  │ │ Rechargeable │
                 └──────▲──────┘ └───────▲──────┘ └───────▲──────┘
                        │               │                │
               ┌────────┴────────┐      │         ┌──────┴──────┐
               │  ServiceTruck   │──────┘         │ ElectricVan │
               └─────────────────┘                └─────────────┘

```

| File               | Responsibility                                                                                                                 |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------ |
| `contracts.go`     | Defines narrow interfaces (`Identifiable`, `Drivable`, `Refuelable`, `Rechargeable`, `DiagnosticCapable`) and sentinel errors. |
| `service_truck.go` | Implements `Drivable`, `Refuelable`, and `DiagnosticCapable` with capacity clamping and interface guards.                      |
| `electric_van.go`  | Implements `Drivable`, `Rechargeable`, and `DiagnosticCapable` with charge clamping and interface guards.                      |
| `operations.go`    | Role-scoped clients (`DispatchRoutes`, `RefuelAtPump`, `ChargeAtDock`, `InspectFleet`).                                        |
| `cmd/main.go`      | Runnable demo exercising each client against only its capable fleet vehicles.                                                  |
| `isp_test.go`      | Black-box tests (`package isp_test`) covering routing, isolated fueling/charging, and diagnostics.                             |

---

## Folder Structure

```text
isp/
├── README.md
├── cmd/
│   └── main.go
├── contracts.go
├── electric_van.go
├── isp_test.go
├── operations.go
└── service_truck.go

```

---

## How to Run

```bash
go run ./solid/isp/cmd/main.go
go test -v -race ./solid/isp/...

```

---

## ISP vs. LSP

- **ISP (consumer surface):** Keeps clients from depending on methods they do not use (e.g., `RefuelAtPump` only knows `Refuelable`).
- **LSP (substitutability):** Ensures every implementation behind a contract actually satisfies its behavioral rules without surprises.

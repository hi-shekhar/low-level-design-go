package srp_test

import (
	"errors"
	"testing"

	"github.com/hi-shekhar/low-level-design-go/solid/srp"
)

// TestFleetLifecycle_EndToEnd verifies the complete cumulative workflow from main.go
// across all four actors (DB, Dispatch, Maintenance, and Finance).
func TestFleetLifecycle_EndToEnd(t *testing.T) {
	// 1. INFRASTRUCTURE / DB TEAM
	vehicleRepo := srp.NewInMemoryVehicleRepository()
	driverRepo := srp.NewInMemoryDriverRepository()

	truck, err := srp.NewVehicle(srp.VehicleParams{
		ID:                    "VEH-001",
		LicensePlate:          "KR-9482X",
		Model:                 "Volvo FH16",
		PurchasePrice:         120000,
		OdometerKm:            49500,
		LastServiceOdometerKm: 40000,
		Status:                srp.StatusAvailable,
	})
	if err != nil {
		t.Fatalf("unexpected error creating vehicle: %v", err)
	}

	driver, err := srp.NewDriver("DRV-101", "Alex Kowalski", srp.LicenseHeavy, true)
	if err != nil {
		t.Fatalf("unexpected error creating driver: %v", err)
	}

	if err := vehicleRepo.Save(truck); err != nil {
		t.Fatalf("failed to save vehicle: %v", err)
	}
	if err := driverRepo.Save(driver); err != nil {
		t.Fatalf("failed to save driver: %v", err)
	}

	// 2. ACTOR: FLEET OPERATIONS / DISPATCH
	dispatchService := srp.NewDispatchService(vehicleRepo, driverRepo)

	assignment, err := dispatchService.AssignDriver(truck.ID, driver.ID)
	if err != nil {
		t.Fatalf("expected dispatch to succeed, got error: %v", err)
	}
	if assignment.VehicleID != truck.ID || assignment.DriverID != driver.ID {
		t.Errorf("unexpected assignment IDs: %+v", assignment)
	}

	// Re-fetch because InMemoryRepository returns clones
	truck, err = vehicleRepo.FindByID(truck.ID)
	if err != nil {
		t.Fatalf("failed to reload vehicle: %v", err)
	}
	driver, err = driverRepo.FindByID(driver.ID)
	if err != nil {
		t.Fatalf("failed to reload driver: %v", err)
	}

	if truck.Status() != srp.StatusInTransit {
		t.Errorf("expected vehicle status %s, got %s", srp.StatusInTransit, truck.Status())
	}
	if driver.IsAvailable() {
		t.Error("expected driver to be unavailable after dispatch")
	}

	// Complete the 800 km trip (49,500 km -> 50,300 km) and release driver
	if err := truck.RecordTrip(800); err != nil {
		t.Fatalf("unexpected error recording trip: %v", err)
	}
	driver.ReleaseFromTrip()
	_ = vehicleRepo.Save(truck)
	_ = driverRepo.Save(driver)

	if truck.OdometerKm() != 50300 {
		t.Errorf("expected odometer 50300, got %.0f", truck.OdometerKm())
	}
	if truck.Status() != srp.StatusAvailable {
		t.Errorf("expected status %s after trip, got %s", srp.StatusAvailable, truck.Status())
	}

	// 3. ACTOR: GARAGE / MAINTENANCE TEAM
	maintenanceService := srp.NewMaintenanceService(vehicleRepo, srp.DefaultServiceIntervalKm)

	if !maintenanceService.IsServiceDue(truck) {
		t.Fatal("expected service to be due after 10,300 km since last service")
	}

	inShop, err := maintenanceService.ScheduleMaintenance(truck.ID)
	if err != nil {
		t.Fatalf("failed to schedule maintenance: %v", err)
	}
	if inShop.Status() != srp.StatusInMaintenance {
		t.Errorf("expected status %s, got %s", srp.StatusInMaintenance, inShop.Status())
	}

	if err := inShop.RecordService(inShop.OdometerKm()); err != nil {
		t.Fatalf("failed to record service: %v", err)
	}
	_ = vehicleRepo.Save(inShop)

	if inShop.Status() != srp.StatusAvailable {
		t.Errorf("expected status %s after service, got %s", srp.StatusAvailable, inShop.Status())
	}
	if inShop.LastServiceOdometerKm() != 50300 {
		t.Errorf("expected last service odometer 50300, got %.0f", inShop.LastServiceOdometerKm())
	}
	if maintenanceService.IsServiceDue(inShop) {
		t.Error("expected service NOT to be due immediately after servicing")
	}

	// 4. ACTOR: ACCOUNTING / FINANCE TEAM
	financeService := srp.NewFleetFinanceService()

	gotValue, err := financeService.CalculateDepreciatedValue(
		truck,
		2,
		srp.DefaultUsefulLifeYears,
		srp.DefaultSalvageRate,
	)
	if err != nil {
		t.Fatalf("unexpected error calculating depreciated value: %v", err)
	}
	// $120,000 purchase, 10% salvage ($12,000), 5 yrs -> $21,600/yr -> after 2 yrs = $76,800
	if gotValue != 76800 {
		t.Errorf("expected depreciated value 76800, got %d", gotValue)
	}

	gotFuelCost, err := financeService.CalculateFuelCostPerKm(420, 800)
	if err != nil {
		t.Fatalf("unexpected error calculating fuel cost: %v", err)
	}
	if gotFuelCost != 0.53 {
		t.Errorf("expected fuel cost 0.53/km, got %.2f", gotFuelCost)
	}
}

// TestDomainInvariants verifies that Vehicle and Services enforce SRP state rules.
func TestDomainInvariants(t *testing.T) {
	t.Run("cannot send in-transit vehicle to maintenance", func(t *testing.T) {
		repo := srp.NewInMemoryVehicleRepository()
		maint := srp.NewMaintenanceService(repo, srp.DefaultServiceIntervalKm)

		v, _ := srp.NewVehicle(srp.VehicleParams{
			ID:            "VEH-002",
			LicensePlate:  "KR-1111A",
			PurchasePrice: 50000,
			Status:        srp.StatusInTransit,
		})
		_ = repo.Save(v)

		_, err := maint.ScheduleMaintenance(v.ID)
		if !errors.Is(err, srp.ErrInvalidStateChange) {
			t.Errorf("expected ErrInvalidStateChange, got %v", err)
		}
	})

	t.Run("cannot dispatch unavailable driver", func(t *testing.T) {
		vRepo := srp.NewInMemoryVehicleRepository()
		dRepo := srp.NewInMemoryDriverRepository()
		dispatch := srp.NewDispatchService(vRepo, dRepo)

		v, _ := srp.NewVehicle(srp.VehicleParams{
			ID:            "VEH-003",
			LicensePlate:  "KR-2222B",
			PurchasePrice: 50000,
			Status:        srp.StatusAvailable,
		})
		d, _ := srp.NewDriver("DRV-202", "Jan Nowak", srp.LicenseLight, false)

		_ = vRepo.Save(v)
		_ = dRepo.Save(d)

		_, err := dispatch.AssignDriver(v.ID, d.ID)
		if !errors.Is(err, srp.ErrDriverUnavailable) {
			t.Errorf("expected ErrDriverUnavailable, got %v", err)
		}
	})
}

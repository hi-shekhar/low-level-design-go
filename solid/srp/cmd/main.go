package main

import (
	"fmt"
	"log"

	"github.com/hi-shekhar/low-level-design-go/solid/srp"
)

func main() {
	if err := runFleetLifecycleDemo(); err != nil {
		log.Fatalf("fleet lifecycle demo failed: %v", err)
	}
}

func runFleetLifecycleDemo() error {
	// ==========================================================================
	// 1. INFRASTRUCTURE / DB TEAM
	// Setup persistence stores and seed initial domain entities.
	// ==========================================================================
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
		return fmt.Errorf("create vehicle: %w", err)
	}

	driver, err := srp.NewDriver("DRV-101", "Alex Kowalski", srp.LicenseHeavy, true)
	if err != nil {
		return fmt.Errorf("create driver: %w", err)
	}

	if err := vehicleRepo.Save(truck); err != nil {
		return fmt.Errorf("save initial vehicle: %w", err)
	}
	if err := driverRepo.Save(driver); err != nil {
		return fmt.Errorf("save initial driver: %w", err)
	}

	// ==========================================================================
	// 2. ACTOR: FLEET OPERATIONS / DISPATCH
	// Assigns an available driver to an available vehicle.
	// ==========================================================================
	dispatchService := srp.NewDispatchService(vehicleRepo, driverRepo)

	assignment, err := dispatchService.AssignDriver(truck.ID, driver.ID)
	if err != nil {
		return fmt.Errorf("dispatch: %w", err)
	}

	// Re-fetch because InMemoryRepository returns clones
	truck, err = vehicleRepo.FindByID(truck.ID)
	if err != nil {
		return fmt.Errorf("reload vehicle: %w", err)
	}
	driver, err = driverRepo.FindByID(driver.ID)
	if err != nil {
		return fmt.Errorf("reload driver: %w", err)
	}

	fmt.Printf("1. Dispatched: %+v\n", assignment)
	fmt.Printf("   Vehicle status: %s | Driver available: %v\n", truck.Status(), driver.IsAvailable())

	// Complete the 800 km trip (49,500 km -> 50,300 km) and release the driver
	if err := truck.RecordTrip(800); err != nil {
		return fmt.Errorf("record trip: %w", err)
	}
	driver.ReleaseFromTrip()

	if err := vehicleRepo.Save(truck); err != nil {
		return fmt.Errorf("save post-trip vehicle: %w", err)
	}
	if err := driverRepo.Save(driver); err != nil {
		return fmt.Errorf("save post-trip driver: %w", err)
	}
	fmt.Printf("   Trip completed. Odometer: %.0f km | Status: %s\n", truck.OdometerKm(), truck.Status())

	// ==========================================================================
	// 3. ACTOR: GARAGE / MAINTENANCE TEAM
	// Checks if service interval (10,000 km) is exceeded and logs maintenance.
	// ==========================================================================
	maintenanceService := srp.NewMaintenanceService(vehicleRepo, srp.DefaultServiceIntervalKm)

	// 50,300 km - 40,000 km = 10,300 km driven since last service -> due!
	if maintenanceService.IsServiceDue(truck) {
		inShop, err := maintenanceService.ScheduleMaintenance(truck.ID)
		if err != nil {
			return fmt.Errorf("schedule maintenance: %w", err)
		}
		fmt.Printf("2. Maintenance scheduled. Status: %s\n", inShop.Status())

		// Mechanic completes the service and resets the service odometer baseline
		if err := inShop.RecordService(inShop.OdometerKm()); err != nil {
			return fmt.Errorf("record service: %w", err)
		}
		if err := vehicleRepo.Save(inShop); err != nil {
			return fmt.Errorf("save serviced vehicle: %w", err)
		}
		truck = inShop
		fmt.Printf("   Service completed. Status: %s | Last service at: %.0f km\n", truck.Status(), truck.LastServiceOdometerKm())
	}

	// ==========================================================================
	// 4. ACTOR: ACCOUNTING / FINANCE TEAM
	// Evaluates asset depreciation and fuel efficiency without touching DB or dispatch.
	// ==========================================================================
	financeService := srp.NewFleetFinanceService()

	currentAssetValue, err := financeService.CalculateDepreciatedValue(
		truck,
		2,
		srp.DefaultUsefulLifeYears,
		srp.DefaultSalvageRate,
	)
	if err != nil {
		return fmt.Errorf("calculate depreciated value: %w", err)
	}
	fuelCostPerKm, err := financeService.CalculateFuelCostPerKm(420, 800)
	if err != nil {
		return fmt.Errorf("calculate fuel cost: %w", err)
	}

	fmt.Println("3. Finance Report:")
	fmt.Printf("   Depreciated value after 2 years: $%d\n", currentAssetValue)
	fmt.Printf("   Trip fuel efficiency: $%.2f/km\n", fuelCostPerKm)

	return nil
}

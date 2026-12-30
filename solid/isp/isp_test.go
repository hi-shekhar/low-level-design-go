package isp_test

import (
	"strings"
	"testing"

	"github.com/hi-shekhar/low-level-design-go/solid/isp"
)

func TestInterfaceSegregationPrinciple_FleetClients(t *testing.T) {
	t.Run("routes mixed vehicles through Drivable without fuel/charge coupling", func(t *testing.T) {
		truck, err := isp.NewServiceTruck("TRK-1", "M2", 200, 100)
		if err != nil {
			t.Fatalf("unexpected truck error: %v", err)
		}
		van := isp.NewElectricVan("VAN-1", "EDV", 60)

		if err := isp.DispatchRoutes([]isp.Drivable{truck, van}, 50); err != nil {
			t.Fatalf("expected DispatchRoutes to succeed, got error: %v", err)
		}
	})

	t.Run("isolates refueling and charging clients to capable vehicles", func(t *testing.T) {
		truck, err := isp.NewServiceTruck("TRK-2", "M2", 200, 150)
		if err != nil {
			t.Fatalf("unexpected truck error: %v", err)
		}
		van := isp.NewElectricVan("VAN-2", "EDV", 80)

		fuel, err := isp.RefuelAtPump([]isp.Refuelable{truck}, 100)
		if err != nil {
			t.Fatalf("unexpected refuel error: %v", err)
		}
		charge, err := isp.ChargeAtDock([]isp.Rechargeable{van}, 40)
		if err != nil {
			t.Fatalf("unexpected charge error: %v", err)
		}

		if fuel["TRK-2"] != 50 {
			t.Errorf("got added fuel %.0f, want 50", fuel["TRK-2"])
		}
		if charge["VAN-2"] != 20 {
			t.Errorf("got added charge %.0f, want 20", charge["VAN-2"])
		}
	})

	t.Run("collects diagnostics across heterogeneous fleet units", func(t *testing.T) {
		truck, err := isp.NewServiceTruck("TRK-3", "M2", 200, 200)
		if err != nil {
			t.Fatalf("unexpected truck error: %v", err)
		}
		van := isp.NewElectricVan("VAN-3", "EDV", 50)

		findings := isp.InspectFleet([]isp.DiagnosticCapable{truck, van})

		if len(findings) != 4 {
			t.Fatalf("got %d findings, want 4: %v", len(findings), findings)
		}

		hasDiesel := false
		hasBMS := false
		for _, line := range findings {
			if strings.Contains(line, "diesel exhaust OK") {
				hasDiesel = true
			}
			if strings.Contains(line, "BMS nominal") {
				hasBMS = true
			}
		}

		if !hasDiesel {
			t.Errorf("expected diagnostics to include %q, got %v", "diesel exhaust OK", findings)
		}
		if !hasBMS {
			t.Errorf("expected diagnostics to include %q, got %v", "BMS nominal", findings)
		}
	})
}

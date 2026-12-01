package components

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestDiffSignalsStaleUnmappedAndChanged(t *testing.T) {
	register := []RegisterComponent{
		{Name: "core-bank-db", Type: "database"},
		{Name: "api-gateway", Type: "service"},
		{Name: "retired-app", Type: "application"}, // absent from snapshot -> stale
	}
	iac := []IacComponent{
		{Name: "core-bank-db", Type: "database"},        // matched, same type
		{Name: "api-gateway", Type: "load-balancer"},    // matched, type drift -> changed
		{Name: "new-analytics-runner", Type: "compute"}, // not in register -> unmapped
	}
	res := Diff(register, iac)
	if !reflect.DeepEqual(res.Stale, []string{"retired-app"}) {
		t.Errorf("Stale = %v, want [retired-app]", res.Stale)
	}
	if !reflect.DeepEqual(res.Unmapped, []string{"new-analytics-runner"}) {
		t.Errorf("Unmapped = %v, want [new-analytics-runner]", res.Unmapped)
	}
	if !reflect.DeepEqual(res.Changed, []string{"api-gateway"}) {
		t.Errorf("Changed = %v, want [api-gateway]", res.Changed)
	}
}

func TestDiffEmptyInputs(t *testing.T) {
	res := Diff(nil, nil)
	if len(res.Stale)+len(res.Unmapped)+len(res.Changed) != 0 {
		t.Fatalf("expected empty result, got %+v", res)
	}
}

func TestDiffChangedOnlyWhenTypeDiffers(t *testing.T) {
	// exact-match same type -> no changed
	no := Diff(
		[]RegisterComponent{{Name: "db", Type: "database"}},
		[]IacComponent{{Name: "db", Type: "database"}},
	)
	if len(no.Changed) != 0 {
		t.Fatalf("expected no changed for identical type, got %v", no.Changed)
	}
	// same name, different type -> changed
	yes := Diff(
		[]RegisterComponent{{Name: "db", Type: "database"}},
		[]IacComponent{{Name: "db", Type: "cluster"}},
	)
	if len(yes.Changed) != 1 || yes.Changed[0] != "db" {
		t.Fatalf("expected changed=[db], got %v", yes.Changed)
	}
}

func TestAddressSharedAcrossRename(t *testing.T) {
	res := Diff(
		[]RegisterComponent{{Name: "core-bank-db", Type: "database", Address: "arn:rds:core"}},
		[]IacComponent{{Name: "core-bank-db-v2", Type: "database", Address: "arn:rds:core"}},
	)
	if !reflect.DeepEqual(res.Stale, []string{"core-bank-db"}) {
		t.Errorf("Stale = %v, want [core-bank-db]", res.Stale)
	}
	if !reflect.DeepEqual(res.Unmapped, []string{"core-bank-db-v2"}) {
		t.Errorf("Unmapped = %v, want [core-bank-db-v2]", res.Unmapped)
	}
	// Shared address lets a human join a rename across the two rows.
	if res.AddressByKey["core-bank-db"] != "arn:rds:core" {
		t.Errorf("core-bank-db address = %q, want arn:rds:core", res.AddressByKey["core-bank-db"])
	}
	if res.AddressByKey["core-bank-db-v2"] != "arn:rds:core" {
		t.Errorf("core-bank-db-v2 address = %q, want arn:rds:core", res.AddressByKey["core-bank-db-v2"])
	}
}

func TestResultJSONRendersLists(t *testing.T) {
	res := Diff(
		[]RegisterComponent{{Name: "old", Type: "app"}, {Name: "db", Type: "database"}},
		[]IacComponent{{Name: "db", Type: "database"}, {Name: "new", Type: "compute"}},
	)
	b, err := ResultJSON(res)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Stale    []string `json:"stale"`
		Unmapped []string `json:"unmapped"`
		Changed  []string `json:"changed"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("ResultJSON not valid: %v\n%s", err, b)
	}
	if len(doc.Stale) != 1 || doc.Stale[0] != "old" {
		t.Errorf("stale = %v, want [old]", doc.Stale)
	}
	if len(doc.Unmapped) != 1 || doc.Unmapped[0] != "new" {
		t.Errorf("unmapped = %v, want [new]", doc.Unmapped)
	}
}

func TestResultJSONOmitsEmptyAddresses(t *testing.T) {
	res := Diff(
		[]RegisterComponent{{Name: "old", Type: "app"}},
		[]IacComponent{{Name: "new", Type: "compute"}},
	)
	b, err := ResultJSON(res)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "address_by_key") {
		t.Errorf("empty address map must be omitted:\n%s", b)
	}
}

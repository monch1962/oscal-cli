// Package components diffs a governed component register against an IaC state
// snapshot and reports drift. It is a change signal only: it never writes to
// the register or SSP and never asserts that a discovered resource satisfies
// a control. The register stays the source of truth; IaC is its eyes on the
// infrastructure layer (see docs/legacy-extraction-schema.md for the
// structure-coupled, adjust-to-client-layout philosophy).
package components

import (
	"encoding/json"
	"sort"
)

// RegisterComponent is one governed component in the register. Name is the
// identity key (the same name used by ssp --components name=uuid). Address is
// an optional stable IaC reference (e.g. a terraform address) used to
// recognise a rename across the register and the snapshot.
type RegisterComponent struct {
	Name    string `json:"name"`
	Type    string `json:"type,omitempty"`
	Address string `json:"address,omitempty"`
}

// IacComponent is one infrastructure resource in an IaC state snapshot,
// flattened to name+type+optional address by the caller (terraform show -json,
// BICEP, CFN).
type IacComponent struct {
	Name    string `json:"name"`
	Type    string `json:"type,omitempty"`
	Address string `json:"address,omitempty"`
}

// Result is a name-keyed drift set between the register and the IaC snapshot.
// Sorted by name for deterministic output.
type Result struct {
	// Stale lists register components absent from the IaC snapshot: the
	// register claims a component the infrastructure no longer declares.
	Stale []string
	// Unmapped lists IaC resources with no matching register component:
	// candidate new components the register has not adopted.
	Unmapped []string
	// Changed lists matched names whose type differs between register and IaC.
	Changed []string
	// AddressByKey maps a component name to its IaC address (from whichever
	// side present), so a rename surfaces as two rows sharing an address.
	AddressByKey map[string]string
}

// Diff computes the name-keyed drift between a governed register and an IaC
// state snapshot. It never mutates either input.
func Diff(register []RegisterComponent, iac []IacComponent) Result {
	regByName := make(map[string]RegisterComponent, len(register))
	for _, c := range register {
		regByName[c.Name] = c
	}
	iacByName := make(map[string]IacComponent, len(iac))
	for _, c := range iac {
		iacByName[c.Name] = c
	}

	var res Result
	res.AddressByKey = make(map[string]string)
	for name, rc := range regByName {
		if rc.Address != "" {
			res.AddressByKey[name] = rc.Address
		}
		if _, ok := iacByName[name]; !ok {
			res.Stale = append(res.Stale, name)
		}
	}
	for name, ic := range iacByName {
		if ic.Address != "" && res.AddressByKey[name] == "" {
			res.AddressByKey[name] = ic.Address
		}
		if _, ok := regByName[name]; !ok {
			res.Unmapped = append(res.Unmapped, name)
		}
	}
	// Equal by name AND by type is unchanged; equal name with a different
	// type is a drift worth surfacing.
	for name, reg := range regByName {
		ir, ok := iacByName[name]
		if !ok {
			continue
		}
		if reg.Type != ir.Type {
			res.Changed = append(res.Changed, name)
		}
	}
	sort.Strings(res.Stale)
	sort.Strings(res.Unmapped)
	sort.Strings(res.Changed)
	return res
}

// ResultJSON renders a drift set as a machine-readable JSON document. An empty
// AddressByKey is omitted (never emitted as an empty object).
func ResultJSON(res Result) ([]byte, error) {
	addr := res.AddressByKey
	if len(addr) == 0 {
		addr = nil // omitempty only fires on nil, not on an empty non-nil map
	}
	return json.MarshalIndent(struct {
		Stale        []string          `json:"stale"`
		Unmapped     []string          `json:"unmapped"`
		Changed      []string          `json:"changed"`
		AddressByKey map[string]string `json:"address_by_key,omitempty"`
	}{
		Stale:        res.Stale,
		Unmapped:     res.Unmapped,
		Changed:      res.Changed,
		AddressByKey: addr,
	}, "", "  ")
}

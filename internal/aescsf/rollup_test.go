package aescsf

import "testing"

func TestComputeRollupAllAttained(t *testing.T) {
	r := ComputeRollup([]SelfFinding{
		{ControlID: "a", Domain: "RISK", Mil: "mil-1", Status: "attained"},
		{ControlID: "b", Domain: "RISK", Mil: "mil-2", Status: "attained"},
	})
	if !r.SPAttained {
		t.Errorf("want SP attained (all practices), got false")
	}
	if r.OverallMil != "mil-3" {
		t.Errorf("overall = %s, want mil-3 (no gap anywhere)", r.OverallMil)
	}
	if len(r.DomainMil) != 0 {
		t.Errorf("domain-mil = %v, want empty", r.DomainMil)
	}
}

func TestComputeRollupWeakestLink(t *testing.T) {
	// ACCESS has a not-attained mil-1 practice, RISK only a not-attained mil-3.
	r := ComputeRollup([]SelfFinding{
		{ControlID: "a", Domain: "ACCESS", Mil: "mil-1", Status: "not-attained"},
		{ControlID: "b", Domain: "ACCESS", Mil: "mil-2", Status: "attained"},
		{ControlID: "c", Domain: "RISK", Mil: "mil-3", Status: "not-attained"},
	})
	if r.SPAttained {
		t.Errorf("want SP not attained (a practice is not-attained), got true")
	}
	if r.DomainMil["ACCESS"] != "mil-1" {
		t.Errorf("ACCESS = %s, want mil-1 (weakest gap)", r.DomainMil["ACCESS"])
	}
	if r.DomainMil["RISK"] != "mil-3" {
		t.Errorf("RISK = %s, want mil-3", r.DomainMil["RISK"])
	}
	if r.OverallMil != "mil-1" {
		t.Errorf("overall = %s, want mil-1 (lowest across domains)", r.OverallMil)
	}
}

func TestComputeRollupPartialIsNotAttained(t *testing.T) {
	// A partial practice is not attained: it must fail the SP claim and count as
	// a gap at its published MIL.
	r := ComputeRollup([]SelfFinding{
		{ControlID: "a", Domain: "PROGRAM", Mil: "mil-2", Status: "partial"},
	})
	if r.SPAttained {
		t.Errorf("want SP not attained for a partial practice")
	}
	if r.DomainMil["PROGRAM"] != "mil-2" {
		t.Errorf("PROGRAM = %s, want mil-2", r.DomainMil["PROGRAM"])
	}
}

const testNS = "https://github.com/monch1962/oscal-cli/ns/aescsf"

func TestReadRollupFromDocument(t *testing.T) {
	// A minimal self-assessment document with the namespaced aescsf props must
	// be read back into the same weak-link rollup.
	doc := `{
	  "assessment-results": {
	    "uuid": "x", "metadata": {"title":"t","version":"1","last-modified":"1970-01-01T00:00:00Z","oscal-version":"1.2.3"},
	    "import-ap": {"href":"urn:test"},
	    "results": [{
	      "uuid": "r",
	      "reviewed-controls": {"control-selections":[{"include-controls":[{"control-id":"a"}]}]},
	      "findings": [
	        {"uuid":"f1","props":[
	          {"name":"status","ns":"` + testNS + `","value":"attained"},
	          {"name":"mil","ns":"` + testNS + `","value":"mil-1"},
	          {"name":"domain","ns":"` + testNS + `","value":"RISK"}
	        ],"target":{"type":"objective-id","target-id":"a","status":{"state":"satisfied"}}},
	        {"uuid":"f2","props":[
	          {"name":"status","ns":"` + testNS + `","value":"not-attained"},
	          {"name":"mil","ns":"` + testNS + `","value":"mil-3"},
	          {"name":"domain","ns":"` + testNS + `","value":"ACCESS"}
	        ],"target":{"type":"objective-id","target-id":"b","status":{"state":"not-satisfied"}}}
	      ]
	    }]
	  }
	}`
	r, err := ReadRollup([]byte(doc))
	if err != nil {
		t.Fatalf("ReadRollup: %v", err)
	}
	if r.SPAttained {
		t.Errorf("want not attained (a not-attained practice present)")
	}
	if r.DomainMil["ACCESS"] != "mil-3" {
		t.Errorf("ACCESS = %s, want mil-3", r.DomainMil["ACCESS"])
	}
	if r.OverallMil != "mil-3" {
		t.Errorf("overall = %s, want mil-3", r.OverallMil)
	}
}

package diff_test

import (
	"encoding/json"
	"testing"

	"github.com/monch1962/oscal-cli/internal/diff"
)

func TestResultJSON(t *testing.T) {
	res := diff.Result{
		Added:   []string{"ism-new1", "ism-new2"},
		Removed: []string{"ism-gone"},
		Changed: []string{"ism-chg"},
	}
	data, err := diff.ResultJSON(res)
	if err != nil {
		t.Fatalf("ResultJSON: %v", err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got["added_count"].(float64) != 2 {
		t.Errorf("added_count = %v, want 2", got["added_count"])
	}
	if got["removed"].([]interface{})[0] != "ism-gone" {
		t.Errorf("removed = %v", got["removed"])
	}
	total := got["total"].(float64)
	if total != 4 {
		t.Errorf("total = %v, want 4", total)
	}
}

package invoice

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDepartment_UnmarshalFixture(t *testing.T) {
	data, err := os.ReadFile(fixturePath(t, "department_get.json"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var d Department
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if d.ID == "" {
		t.Error("ID empty")
	}
	if d.Email != "tanaka@example.test" {
		t.Errorf("Email = %q", d.Email)
	}
	if d.PeppolID != "0088:0000000000001" {
		t.Errorf("PeppolID = %q", d.PeppolID)
	}
}

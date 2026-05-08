package invoice

import (
	"encoding/json"
	"os"
	"testing"
)

func TestPartner_UnmarshalFixtureWithPaymentDeadline(t *testing.T) {
	data, err := os.ReadFile(fixturePath(t, "partner_get.json"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var p Partner
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if p.Name != "Sample Corp" {
		t.Errorf("Name = %q", p.Name)
	}
	if len(p.Departments) != 1 {
		t.Fatalf("Departments length = %d", len(p.Departments))
	}
	if p.PaymentDeadlineSetting == nil {
		t.Fatal("PaymentDeadlineSetting is nil")
	}
	if p.PaymentDeadlineSetting.DueMonth != "next_month" {
		t.Errorf("DueMonth = %q", p.PaymentDeadlineSetting.DueMonth)
	}
	if p.PaymentDeadlineSetting.DueDate != 31 {
		t.Errorf("DueDate = %d", p.PaymentDeadlineSetting.DueDate)
	}
	if p.PaymentDeadlineSetting.ContingencyDay != "keep_as_is" {
		t.Errorf("ContingencyDay = %q", p.PaymentDeadlineSetting.ContingencyDay)
	}
}

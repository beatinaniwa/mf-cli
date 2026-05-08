package invoice

import (
	"encoding/json"
	"os"
	"testing"
)

func TestItem_UnmarshalFixturePreservesStringPrice(t *testing.T) {
	data, err := os.ReadFile(fixturePath(t, "item_get.json"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var it Item
	if err := json.Unmarshal(data, &it); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if it.Price != "10000.25" {
		t.Errorf("Price = %q (want exact decimal)", it.Price)
	}
	if it.Excise != "ten_percent" {
		t.Errorf("Excise = %q", it.Excise)
	}
}

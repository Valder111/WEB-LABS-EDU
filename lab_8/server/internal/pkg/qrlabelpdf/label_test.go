package qrlabelpdf

import "testing"

func TestLabelLines(t *testing.T) {
	if inventLine(42) != "Инв. № 42" {
		t.Fatal(inventLine(42))
	}
	if factoryLine("") != "Завод. № " {
		t.Fatal(factoryLine(""))
	}
	if factoryLine("SN-1") != "Завод. № SN-1" {
		t.Fatal(factoryLine("SN-1"))
	}
}

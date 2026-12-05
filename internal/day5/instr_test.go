package day5

import "testing"

func TestReplaceInstr(t *testing.T) {
	acc := int64(81)
	i := Instr{
		T:    Replace,
		ValA: 1,
		ValB: 9,
	}

	i.Run(&acc)
	if acc != 89 {
		t.Fatalf("Expected 89, got: %d", acc)
	}
}

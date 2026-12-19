package model

import "testing"

// TKT-02 四态 + 完全可回退
func TestValidStates(t *testing.T) {
	for _, s := range []string{StatePending, Stateworking, StateVerifying, StateClosed} {
		if !ValidStates[s] {
			t.Errorf("状态 %s 应合法", s)
		}
	}
	if ValidStates["unknown"] {
		t.Error("非法状态应被拒")
	}
}

// TKT-05a SLA 阈值分级
func TestSLADays(t *testing.T) {
	want := map[string]int{"P0": 1, "P1": 3, "P2": 7, "P3": 14}
	for k, v := range want {
		if SLADays[k] != v {
			t.Errorf("优先级 %s 应为 %d 天，实际 %d", k, v, SLADays[k])
		}
	}
	if len(SLADays) != 4 {
		t.Errorf("应有 4 个优先级，实际 %d", len(SLADays))
	}
}

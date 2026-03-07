package core

import (
	"testing"
)

func TestPlansCount(t *testing.T) {
	tests := []struct {
		name  string
		plans []Plan
		want  int
	}{
		{
			name:  "plansが空の場合は0を返す",
			plans: []Plan{},
			want:  0,
		},
		{
			name: "plansの要素数が1の場合は1を返す",
			plans: []Plan{
				nil, // Dummy plan
			},
			want: 1,
		},
		{
			name: "plansの要素数が複数の場合は正しい数を返す",
			plans: []Plan{
				nil,
				nil,
				nil,
			},
			want: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plans := NewPlans(tt.plans)
			if got := plans.Count(); got != tt.want {
				t.Errorf("Count() = %d, want %d", got, tt.want)
			}
		})
	}
}

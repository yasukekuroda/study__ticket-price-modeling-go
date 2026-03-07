package customer

import (
	"testing"
)

func TestAgeNew(t *testing.T) {
	tests := []struct {
		name    string
		value   int
		wantErr bool
	}{
		{
			name:    "マイナス値の場合、例外が発生する",
			value:   -1,
			wantErr: true,
		},
		{
			name:    "200より大きい値の場合、例外が発生する",
			value:   201,
			wantErr: true,
		},
		{
			name:    "0の場合、インスタンス生成する",
			value:   0,
			wantErr: false,
		},
		{
			name:    "200の場合、インスタンス生成する",
			value:   200,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewAge(tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAge() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

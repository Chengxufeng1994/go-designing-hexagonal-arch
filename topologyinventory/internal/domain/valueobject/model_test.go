package valueobject_test

import (
	"errors"
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewModel(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantErr   error
	}{
		{
			name:      "normalizes valid model",
			input:     "xyz0001",
			wantValue: "XYZ0001",
		},
		{
			name:    "rejects invalid model",
			input:   "abc",
			wantErr: valueobject.ErrInvalidModel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model, err := valueobject.NewModel(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if model.Value() != tt.wantValue {
				t.Fatalf("expected model %q, got %q", tt.wantValue, model.Value())
			}

			if !model.Equal(valueobject.Model(tt.wantValue)) {
				t.Fatalf("expected model equality for %q", tt.wantValue)
			}
		})
	}
}

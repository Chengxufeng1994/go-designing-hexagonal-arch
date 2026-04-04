package valueobject_test

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestActivity(t *testing.T) {
	tests := []struct {
		name           string
		srcHost        string
		dstHost        string
		wantSrcHost    string
		wantDstHost    string
		wantStringRepr string
	}{
		{
			name:           "creates value object",
			srcHost:        "router-01",
			dstHost:        "switch-01",
			wantSrcHost:    "router-01",
			wantDstHost:    "switch-01",
			wantStringRepr: "Activity {\n  srcHost = router-01\n  dstHost = switch-01\n}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activity := valueobject.NewActivity(tt.srcHost, tt.dstHost)

			if activity.SrcHost() != tt.wantSrcHost {
				t.Fatalf("expected srcHost %q, got %q", tt.wantSrcHost, activity.SrcHost())
			}

			if activity.DstHost() != tt.wantDstHost {
				t.Fatalf("expected dstHost %q, got %q", tt.wantDstHost, activity.DstHost())
			}

			if activity.String() != tt.wantStringRepr {
				t.Fatalf("unexpected activity string %q", activity.String())
			}
		})
	}
}

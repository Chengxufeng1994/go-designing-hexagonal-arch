package policy_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"topologyinventory/internal/domain/policy"
	"topologyinventory/internal/domain/valueobject"
)

func TestEventParsers(t *testing.T) {
	tests := []struct {
		name         string
		parser       policy.EventParser
		file         string
		wantErr      error
		wantID       string
		wantProtocol valueobject.Protocol
		wantSrcHost  string
		wantDstHost  string
		wantTime     time.Time
	}{
		{
			name:         "regex parser parses valid event file",
			parser:       policy.RegexEventParser{},
			file:         filepath.Join("..", "..", "..", "testdata", "event", "valid.txt"),
			wantID:       "64865+",
			wantProtocol: valueobject.ProtocolIPV6,
			wantSrcHost:  "casanova.58183",
			wantDstHost:  "menuvivofibra.br.domain",
			wantTime:     time.Date(0, time.January, 1, 0, 44, 6, 906367000, time.UTC),
		},
		{
			name:         "split parser parses valid event file",
			parser:       policy.SplitEventParser{},
			file:         filepath.Join("..", "..", "..", "testdata", "event", "valid.txt"),
			wantID:       "64865+",
			wantProtocol: valueobject.ProtocolIPV6,
			wantSrcHost:  "casanova.58183",
			wantDstHost:  "menuvivofibra.br.domain",
			wantTime:     time.Date(0, time.January, 1, 0, 44, 6, 906367000, time.UTC),
		},
		{
			name:    "regex parser rejects invalid event file",
			parser:  policy.RegexEventParser{},
			file:    filepath.Join("..", "..", "..", "testdata", "event", "invalid.txt"),
			wantErr: valueobject.ErrInvalidParsePolicyType,
		},
		{
			name:    "split parser rejects invalid event file",
			parser:  policy.SplitEventParser{},
			file:    filepath.Join("..", "..", "..", "testdata", "event", "invalid.txt"),
			wantErr: valueobject.ErrInvalidParsePolicyType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := readEventLines(t, tt.file)

			got, err := tt.parser.ParseEvent(lines[0])
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if !got.Timestamp.Equal(tt.wantTime) {
				t.Fatalf("expected timestamp %v, got %v", tt.wantTime, got.Timestamp)
			}

			if got.ID.Value() != tt.wantID {
				t.Fatalf("expected event id %q, got %q", tt.wantID, got.ID.Value())
			}

			if got.Protocol != tt.wantProtocol {
				t.Fatalf(
					"expected protocol %q, got %q",
					tt.wantProtocol.Value(),
					got.Protocol.Value(),
				)
			}

			if got.Activity.SrcHost() != tt.wantSrcHost {
				t.Fatalf("expected srcHost %q, got %q", tt.wantSrcHost, got.Activity.SrcHost())
			}

			if got.Activity.DstHost() != tt.wantDstHost {
				t.Fatalf("expected dstHost %q, got %q", tt.wantDstHost, got.Activity.DstHost())
			}
		})
	}
}

func readEventLines(t *testing.T, path string) []string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

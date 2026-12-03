package bpjs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateSignature(t *testing.T) {
	tests := []struct {
		name           string
		consumerID     string
		consumerSecret string
		timestamp      string
		want           string
	}{
		{
			name:           "known input produces expected signature",
			consumerID:     "cons123",
			consumerSecret: "rahasia",
			timestamp:      "1700000000",
			want:           "4vwly75JXWo8hHL6QAffGa+L6zEcUVAAuOaZDPQoAg4=",
		},
		{
			name:           "different timestamp produces different signature",
			consumerID:     "cons123",
			consumerSecret: "rahasia",
			timestamp:      "1700000001",
			want:           "og03mJ4cipN2HPip3ngSg2cyKIC8GkqEJ0z48+/ztGE=",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateSignature(tt.consumerID, tt.consumerSecret, tt.timestamp)
			assert.Equal(t, tt.want, got)
		})
	}
}

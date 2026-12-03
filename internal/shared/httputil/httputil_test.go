package httputil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildVersionedPublicURL(t *testing.T) {
	tests := []struct {
		name    string
		bucket  string
		key     string
		version int64
		want    string
	}{
		{
			name:    "version zero has no query string",
			bucket:  "ticket",
			key:     "a.png",
			version: 0,
			want:    "/storage/ticket/a.png",
		},
		{
			name:    "version above zero has query string",
			bucket:  "ticket",
			key:     "a.png",
			version: 1,
			want:    "/storage/ticket/a.png?v=1",
		},
		{
			name:    "empty key return empty string",
			bucket:  "ticket",
			key:     "",
			version: 0,
			want:    "",
		},
		{
			name:    "version above zero with empty key return empty string",
			bucket:  "ticket",
			key:     "",
			version: 1,
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildVersionedPublicURL(tt.bucket, tt.key, tt.version)
			assert.Equal(t, tt.want, got)
		})
	}
}

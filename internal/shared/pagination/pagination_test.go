package pagination

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParams_Normalize(t *testing.T) {
	tests := []struct {
		name  string
		input Params
		want  Params
	}{
		{
			name:  "zero values get defaults",
			input: Params{},
			want:  Params{Page: DefaultPage, Limit: DefaultLimit},
		},
		{
			name:  "negative values get defaults",
			input: Params{Page: -1, Limit: -5},
			want:  Params{Page: DefaultPage, Limit: DefaultLimit},
		},
		{
			name:  "valid values are kept",
			input: Params{Page: 3, Limit: 25},
			want:  Params{Page: 3, Limit: 25},
		},
		{
			name:  "limit above max is capped",
			input: Params{Page: 1, Limit: MaxLimit + 1},
			want:  Params{Page: 1, Limit: MaxLimit},
		},
		{
			name:  "limit equal to max is kept",
			input: Params{Page: 1, Limit: MaxLimit},
			want:  Params{Page: 1, Limit: MaxLimit},
		},
		{
			name:  "search and sort fields are untouched",
			input: Params{Search: "printer", SortBy: "name", SortType: "asc"},
			want:  Params{Page: DefaultPage, Limit: DefaultLimit, Search: "printer", SortBy: "name", SortType: "asc"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input
			got.Normalize()

			assert.Equal(t, tt.want, got)
		})
	}
}

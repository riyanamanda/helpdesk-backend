package response

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"

	"github.com/riyanamanda/helpdesk-backend/internal/shared/apperr"
)

func TestStatusOf(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{
			name: "invalid request maps to 400",
			err:  apperr.BadRequest("invalid request"),
			want: http.StatusBadRequest,
		},
		{
			name: "not found maps to 404",
			err:  apperr.NotFound("resource"),
			want: http.StatusNotFound,
		},
		{
			name: "unauthorized maps to 401",
			err:  apperr.Unauthorized(apperr.CodeUnauthorized, "unauthorized"),
			want: http.StatusUnauthorized,
		},
		{
			name: "forbidden maps to 403",
			err:  apperr.Forbidden("forbidden"),
			want: http.StatusForbidden,
		},
		{
			name: "already exists maps to 409",
			err:  apperr.AlreadyExists("resource"),
			want: http.StatusConflict,
		},
		{
			name: "rate limit maps to 429",
			err:  apperr.RateLimited("rate limit", 10),
			want: http.StatusTooManyRequests,
		},
		{
			name: "internal server error maps to 500",
			err:  &apperr.Error{Kind: apperr.KindInternal},
			want: http.StatusInternalServerError,
		},
		{
			name: "not found error wrapper maps to 404",
			err:  fmt.Errorf("repo: %w", apperr.NotFound("resource")),
			want: http.StatusNotFound,
		},
		{
			name: "echo defaults method not allowed maps to 405",
			err:  echo.ErrMethodNotAllowed,
			want: http.StatusMethodNotAllowed,
		},
		{
			name: "echo http error maps to 418",
			err:  echo.NewHTTPError(http.StatusTeapot, "x"),
			want: http.StatusTeapot,
		},
		{
			name: "basic error maps to 500",
			err:  errors.New("boom"),
			want: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StatusOf(tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}

package validation

import (
	"mime/multipart"
	"net/textproto"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/riyanamanda/helpdesk-backend/internal/shared/apperr"
)

func TestValidateImage(t *testing.T) {
	const maxSize = 1024
	allowed := map[string]bool{"image/png": true, "image/jpeg": true}

	tests := []struct {
		name    string
		header  *multipart.FileHeader
		wantErr string
	}{
		{
			name:    "nil header is allowed",
			header:  nil,
			wantErr: "",
		},
		{
			name:    "file larger than max size is rejected",
			header:  newFileHeader(maxSize+1, "image/png"),
			wantErr: "file is too large",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateImage(tt.header, maxSize, allowed)

			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}

			var appErr *apperr.Error
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, apperr.KindInvalid, appErr.Kind)
			assert.Equal(t, tt.wantErr, appErr.Message)
		})
	}
}

func newFileHeader(size int64, contentType string) *multipart.FileHeader {
	return &multipart.FileHeader{
		Size:   size,
		Header: textproto.MIMEHeader{"Content-Type": []string{contentType}},
	}
}

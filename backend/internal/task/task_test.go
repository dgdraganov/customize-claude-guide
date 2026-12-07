package task

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeTitle(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "keeps a valid title", input: "Buy milk", want: "Buy milk"},
		{name: "trims surrounding whitespace", input: "  Buy milk \n", want: "Buy milk"},
		{name: "accepts the maximum length", input: strings.Repeat("a", MaxTitleLength), want: strings.Repeat("a", MaxTitleLength)},
		{name: "counts characters, not bytes", input: strings.Repeat("é", MaxTitleLength), want: strings.Repeat("é", MaxTitleLength)},
		{name: "rejects an empty title", input: "", wantErr: ErrInvalidTitle},
		{name: "rejects a whitespace-only title", input: "   ", wantErr: ErrInvalidTitle},
		{name: "rejects a title that is too long", input: strings.Repeat("a", MaxTitleLength+1), wantErr: ErrInvalidTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeTitle(tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NormalizeTitle(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("NormalizeTitle(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

package apperr

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"
)

func TestReviewApperrWrapAndUnwrap(t *testing.T) {
	if Wrap(Encrypted, nil) != nil {
		t.Fatal("Wrap(nil) must return nil")
	}

	sentinel := errors.New("boom")
	wrapped := fmt.Errorf("outer: %w", Wrap(InvalidPDF, sentinel))

	if !errors.Is(wrapped, sentinel) {
		t.Fatal("errors.Is must find underlying sentinel")
	}
	var ae *Error
	if !errors.As(wrapped, &ae) || ae.Code != InvalidPDF {
		t.Fatalf("errors.As got %+v, want %q", ae, InvalidPDF)
	}
	if CodeOf(wrapped) != InvalidPDF {
		t.Fatalf("CodeOf = %q, want %q", CodeOf(wrapped), InvalidPDF)
	}
}

func TestReviewApperrFallbacksAndFormat(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want Code
	}{
		{"plain", errors.New("something failed"), Unknown},
		{"cancelled", context.Canceled, Cancelled},
		{"deadline", context.DeadlineExceeded, Timeout},
		{"not-exist", fs.ErrNotExist, NotFound},
		{"permission", fs.ErrPermission, Unknown},
		{"explicit", New(WrongPassword, "bad password"), WrongPassword},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CodeOf(tc.err); got != tc.want {
				t.Fatalf("CodeOf = %q, want %q", got, tc.want)
			}
			formatted := Format(tc.err)
			prefix := "E:" + string(tc.want) + "|"
			if !strings.HasPrefix(formatted.Error(), prefix) {
				t.Fatalf("Format = %q, want prefix %q", formatted.Error(), prefix)
			}
			if !errors.Is(formatted, tc.err) {
				t.Fatal("Format must preserve error chain")
			}
		})
	}
	if Format(nil) != nil {
		t.Fatal("Format(nil) must return nil")
	}
}

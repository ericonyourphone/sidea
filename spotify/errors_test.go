package spotify

import (
	"errors"
	"fmt"
	"testing"

	"github.com/ericonyourphone/sidea/source"
	spotifyapi "github.com/zmb3/spotify/v2"
)

func TestWrapPlayerError(t *testing.T) {
	other := errors.New("boom")
	cases := []struct {
		name string
		in   error
		want error // sentinel expected via errors.Is, or nil for pass-through
	}{
		{"nil", nil, nil},
		{"non-spotify error passes through", other, nil},
		{"404 no active device", spotifyapi.Error{Status: 404, Message: "Player command failed: No active device found"}, source.ErrNoActiveDevice},
		{"404 any message", spotifyapi.Error{Status: 404, Message: "Device not found"}, source.ErrNoActiveDevice},
		{"403 premium", spotifyapi.Error{Status: 403, Message: "Player command failed: Premium required"}, source.ErrPremiumRequired},
		{"403 other", spotifyapi.Error{Status: 403, Message: "Forbidden"}, nil},
		{"403 restriction", spotifyapi.Error{Status: 403, Message: "Player command failed: Restriction violated"}, source.ErrPlaybackRestricted},
		{"wrapped 404", fmt.Errorf("play: %w", spotifyapi.Error{Status: 404, Message: "x"}), source.ErrNoActiveDevice},
		{"500 device not ready", spotifyapi.Error{Status: 500, Message: "Server error."}, source.ErrDeviceUnavailable},
		{"502 device not ready", spotifyapi.Error{Status: 502, Message: "Bad gateway."}, source.ErrDeviceUnavailable},
		{"api 404 no active device", &APIError{StatusCode: 404, Body: `{"error":{"message":"No active device found"}}`}, source.ErrNoActiveDevice},
		{"api 403 premium", &APIError{StatusCode: 403, Body: `{"error":{"message":"Premium required"}}`}, source.ErrPremiumRequired},
		{"api 403 scope", &APIError{StatusCode: 403, Body: `{"error":{"message":"Insufficient client scope"}}`}, source.ErrInsufficientScope},
		{"api 403 restriction", &APIError{StatusCode: 403, Body: `{"error":{"message":"Restriction violated"}}`}, source.ErrPlaybackRestricted},
		{"api 403 other", &APIError{StatusCode: 403, Body: `{"error":{"message":"Forbidden"}}`}, nil},
		{"api 500 device not ready", &APIError{StatusCode: 500, Body: "Server error"}, source.ErrDeviceUnavailable},
		{"wrapped api 404", fmt.Errorf("queue: %w", &APIError{StatusCode: 404, Body: "x"}), source.ErrNoActiveDevice},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := wrapPlayerError(tc.in)
			if tc.in == nil {
				if got != nil {
					t.Fatalf("got %v, want nil", got)
				}
				return
			}
			if tc.want == nil {
				if got != tc.in { //nolint:errorlint // identity check is intended
					t.Fatalf("got %v, want original error unchanged", got)
				}
				return
			}
			if !errors.Is(got, tc.want) {
				t.Fatalf("got %v, want errors.Is %v", got, tc.want)
			}
			// The original Spotify error must stay inspectable.
			var sErr spotifyapi.Error
			var apiErr *APIError
			if !errors.As(got, &sErr) && !errors.As(got, &apiErr) {
				t.Fatal("wrapped error should still unwrap to spotifyapi.Error or *APIError")
			}
		})
	}
}

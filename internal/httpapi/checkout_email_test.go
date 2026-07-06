package httpapi

import (
	"strings"
	"testing"

	"coffeemug/backend/internal/store"
)

// Paystack's Initialize rejects non-real TLDs (invalid_email_address), so a
// guest's stored @guest.coffeemug.local address must never reach it.
func TestPaystackEmail(t *testing.T) {
	t.Run("registered user keeps their real email", func(t *testing.T) {
		u := &store.User{ID: 3, Email: "ama@example.com", IsGuest: false}
		if got := paystackEmail(u); got != "ama@example.com" {
			t.Fatalf("paystackEmail() = %q, want the user's own email", got)
		}
	})

	t.Run("guest gets a format-valid stand-in, never the .local address", func(t *testing.T) {
		u := &store.User{ID: 7, Email: "guest-abc@guest.coffeemug.local", IsGuest: true}
		got := paystackEmail(u)
		if got != "guest-7@"+paystackGuestEmailDomain {
			t.Fatalf("paystackEmail() = %q, want guest-7@%s", got, paystackGuestEmailDomain)
		}
		if strings.Contains(got, ".local") {
			t.Fatalf("paystackEmail() = %q must not leak the non-routable domain", got)
		}
	})
}

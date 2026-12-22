package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheRootRedirectsGuestsToLogin(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/").AssertFound().AssertRedirectToRoute("login")
	client.Get("/login").AssertOK().AssertInertia("Login")
}

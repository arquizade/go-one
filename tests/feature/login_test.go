package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/support/passwords"
	"app/tests"
)

func TestLoginWorksWithDatabaseSessions(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "database",
	}))

	password := "correct-horse-battery-staple"
	hashed, err := passwords.Make(password)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.User, func(user *models.User) {
		user.Email = "admin@example.com"
		user.Password = hashed
		user.Status = "active"
	})

	browser := client.NewBrowser()
	browser.PostJSON("/login", map[string]any{
		"email":    "admin@example.com",
		"password": password,
	}).AssertRedirect("/dashboard")
	browser.Get("/dashboard").AssertOK()
}

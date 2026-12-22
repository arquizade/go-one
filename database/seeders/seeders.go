package seeders

import (
	"context"
	"errors"
	"os"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
	"app/support/passwords"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	clientID := os.Getenv("POC_CLIENT_ID")
	if clientID == "" {
		return errors.New("POC_CLIENT_ID is not set")
	}

	hashed, err := passwords.Make("correct-horse-battery-staple")
	if err != nil {
		return err
	}
	now := time.Now()

	user := models.User{
		Name:            "Portal Admin",
		Email:           "admin@example.com",
		EmailVerifiedAt: &now,
		Password:        hashed,
		Status:          "active",
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	tenant := models.Tenant{Name: "Acme", Slug: "acme", Status: "active"}
	if err := model.Create(ctx, &tenant); err != nil {
		return err
	}

	membership := models.TenantMembership{
		TenantID:   tenant.ID,
		UserID:     user.ID,
		MemberRole: "tenant_admin",
		Status:     "active",
	}
	if err := model.Create(ctx, &membership); err != nil {
		return err
	}

	app := models.Application{
		Name:          "App 1",
		OAuthClientID: clientID,
		LaunchURL:     "http://localhost:8001",
		Active:        true,
	}
	if err := model.Create(ctx, &app); err != nil {
		return err
	}

	role := models.Role{ApplicationID: app.ID, Name: "app1:admin"}
	if err := model.Create(ctx, &role); err != nil {
		return err
	}

	access := models.UserApplication{UserID: user.ID, TenantID: tenant.ID, ApplicationID: app.ID}
	if err := model.Create(ctx, &access); err != nil {
		return err
	}

	assignment := models.UserRole{UserID: user.ID, TenantID: tenant.ID, RoleID: role.ID}

	return model.Create(ctx, &assignment)
}

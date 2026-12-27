package seeders

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
	"app/support/passwords"
)

//nolint:gochecknoglobals // Framework registry, read by bootstrap.Options.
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
		return fmt.Errorf("hash seed password: %w", err)
	}

	user, tenant, err := seedAdmin(ctx, hashed)
	if err != nil {
		return err
	}

	return seedApplication(ctx, clientID, user.ID, tenant.ID)
}

func seedAdmin(ctx context.Context, hashed string) (models.User, models.Tenant, error) {
	now := time.Now()

	user := models.User{
		Name:            "Portal Admin",
		Email:           "admin@example.com",
		EmailVerifiedAt: &now,
		Password:        hashed,
		Status:          "active",
	}
	if err := model.Create(ctx, &user); err != nil {
		return user, models.Tenant{}, fmt.Errorf("create seed user: %w", err)
	}

	tenant := models.Tenant{Name: "Acme", Slug: "acme", Status: "active"}
	if err := model.Create(ctx, &tenant); err != nil {
		return user, tenant, fmt.Errorf("create seed tenant: %w", err)
	}

	membership := models.TenantMembership{
		TenantID:   tenant.ID,
		UserID:     user.ID,
		MemberRole: "tenant_admin",
		Status:     "active",
	}
	if err := model.Create(ctx, &membership); err != nil {
		return user, tenant, fmt.Errorf("create seed tenant membership: %w", err)
	}

	return user, tenant, nil
}

func seedApplication(ctx context.Context, clientID string, userID, tenantID uuid.UUID) error {
	app := models.Application{
		Name:          "App 1",
		OAuthClientID: clientID,
		LaunchURL:     "https://app1.test",
		Active:        true,
	}
	if err := model.Create(ctx, &app); err != nil {
		return fmt.Errorf("create seed application: %w", err)
	}

	role := models.Role{ApplicationID: app.ID, Name: "app1:admin"}
	if err := model.Create(ctx, &role); err != nil {
		return fmt.Errorf("create seed role: %w", err)
	}

	access := models.UserApplication{UserID: userID, TenantID: tenantID, ApplicationID: app.ID}
	if err := model.Create(ctx, &access); err != nil {
		return fmt.Errorf("create seed application access: %w", err)
	}

	assignment := models.UserRole{UserID: userID, TenantID: tenantID, RoleID: role.ID}
	if err := model.Create(ctx, &assignment); err != nil {
		return fmt.Errorf("create seed role assignment: %w", err)
	}

	return nil
}

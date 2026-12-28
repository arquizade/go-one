package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"
)

func createSSOTables(ctx context.Context) error {
	for _, create := range []func(context.Context) error{
		createTenantsTable,
		createTenantMembershipsTable,
		createApplicationsTable,
		createRolesTable,
		createUserApplicationsTable,
		createUserRolesTable,
	} {
		if err := create(ctx); err != nil {
			return err
		}
	}

	return nil
}

func createTenantsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "tenants", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("slug").Unique()
		table.String("status").Default("active")
		table.Timestamps()
	}); err != nil {
		return fmt.Errorf("create tenants table: %w", err)
	}

	return nil
}

func createTenantMembershipsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "tenant_memberships", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.String("member_role").Default("member")
		table.String("status").Default("active")
		table.Timestamps()

		table.Unique("tenant_id", "user_id")
	}); err != nil {
		return fmt.Errorf("create tenant_memberships table: %w", err)
	}

	return nil
}

func createApplicationsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "applications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("oauth_client_id").Unique()
		table.String("launch_url")
		table.String("backchannel_logout_url").Nullable()
		table.Boolean("active").Default(true)
		table.Timestamps()
	}); err != nil {
		return fmt.Errorf("create applications table: %w", err)
	}

	return nil
}

func createRolesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("application_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("application_id", "name")
	}); err != nil {
		return fmt.Errorf("create roles table: %w", err)
	}

	return nil
}

func createUserApplicationsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "user_applications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("application_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("user_id", "tenant_id", "application_id")
	}); err != nil {
		return fmt.Errorf("create user_applications table: %w", err)
	}

	return nil
}

func createUserRolesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("role_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("user_id", "tenant_id", "role_id")
	}); err != nil {
		return fmt.Errorf("create user_roles table: %w", err)
	}

	return nil
}

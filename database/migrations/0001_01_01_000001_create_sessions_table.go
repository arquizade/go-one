package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"
)

func createSessionsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "sessions", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.UUID("user_id").Nullable().Index()
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.LongText("payload")
		table.Timestamp("last_activity").Index()
	}); err != nil {
		return fmt.Errorf("create sessions table: %w", err)
	}

	return nil
}

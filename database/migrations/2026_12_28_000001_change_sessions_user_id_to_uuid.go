package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"
)

func changeSessionsUserIDToUUID(ctx context.Context) error {
	if err := schema.Alter(ctx, "sessions", func(table *schema.Blueprint) {
		table.UUID("user_id").Nullable().Change().Using("user_id::text::uuid")
	}); err != nil {
		return fmt.Errorf("change sessions user_id to uuid: %w", err)
	}

	return nil
}

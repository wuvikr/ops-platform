package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Enum("role", "admin", "viewer").Default("viewer")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHostsTable(ctx context.Context) error {
	return schema.Create(ctx, "hosts", func(table *schema.Blueprint) {
		table.ID()
		table.String("hostname").Unique()
		table.String("ip").Length(45).Unique()
		table.Enum("status", "online", "offline", "maintenance")
		table.Enum("environment", "prod", "staging", "dev")
		table.String("os").Nullable()
		table.String("owner").Nullable()
		table.String("business_line").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("status")
		table.Index("environment")
		table.Index("business_line")
	})
}

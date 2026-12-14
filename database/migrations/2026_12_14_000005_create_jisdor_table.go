package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createJisdorTable(ctx context.Context) error {
	return schema.Create(ctx, "jisdor", func(table *schema.Blueprint) {
		table.ID()
		table.Date("tanggal").Unique()
		table.Decimal("nilai", 14, 2)
		table.Timestamp("diambil_pada")
		table.Timestamps()
	})
}

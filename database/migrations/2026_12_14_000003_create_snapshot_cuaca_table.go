package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSnapshotCuacaTable(ctx context.Context) error {
	return schema.Create(ctx, "snapshot_cuaca", func(table *schema.Blueprint) {
		table.ID()
		table.String("kode_wilayah").Length(20)
		table.JSON("data")
		table.Timestamp("diambil_pada")
		table.Timestamps()

		table.Index("kode_wilayah", "diambil_pada")
		table.Index("diambil_pada")
	})
}

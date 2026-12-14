package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGempaTable(ctx context.Context) error {
	return schema.Create(ctx, "gempa", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamp("terjadi_pada")
		table.Double("lintang")
		table.Double("bujur")
		table.Double("magnitudo")
		table.Double("kedalaman_km")
		table.String("lokasi")
		table.String("potensi")
		table.Text("dirasakan").Nullable()
		table.Timestamp("diambil_pada")
		table.Timestamps()

		table.Unique("terjadi_pada", "lintang", "bujur")
		table.Index("terjadi_pada")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWilayahTable(ctx context.Context) error {
	return schema.Create(ctx, "wilayah", func(table *schema.Blueprint) {
		table.ID()
		table.String("kode").Length(20).Unique()
		table.String("nama")
		table.String("kecamatan")
		table.String("kota")
		table.String("provinsi")
		table.Timestamps()

		table.Index("nama")
		table.Index("kecamatan")
		table.Index("kota")
	})
}

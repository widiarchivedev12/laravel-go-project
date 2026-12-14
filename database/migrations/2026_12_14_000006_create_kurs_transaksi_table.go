package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createKursTransaksiTable(ctx context.Context) error {
	return schema.Create(ctx, "kurs_transaksi", func(table *schema.Blueprint) {
		table.ID()
		table.Char("mata_uang").Length(3)
		table.Date("tanggal")
		table.BigInteger("nominal")
		table.Decimal("beli", 14, 2)
		table.Decimal("jual", 14, 2)
		table.Timestamp("diambil_pada")
		table.Timestamps()

		table.Unique("mata_uang", "tanggal")
		table.Index("tanggal")
	})
}

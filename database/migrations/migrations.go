package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_14_000001_create_gempa_table", Run: createGempaTable},
	{Name: "2026_12_14_000002_create_wilayah_table", Run: createWilayahTable},
	{Name: "2026_12_14_000003_create_snapshot_cuaca_table", Run: createSnapshotCuacaTable},
	{Name: "2026_12_14_000004_unique_gempa_by_time", Run: uniqueGempaByTime},
	{Name: "2026_12_14_000005_create_jisdor_table", Run: createJisdorTable},
	{Name: "2026_12_14_000006_create_kurs_transaksi_table", Run: createKursTransaksiTable},
}

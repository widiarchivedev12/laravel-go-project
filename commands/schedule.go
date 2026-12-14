package commands

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"app/actions"
	"app/models"
)

const retensiSnapshotCuacaHari = 30

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	s.Call("pantau-gempa", PantauGempa).EveryFiveMinutes().WithoutOverlappingFor(time.Minute)
	s.Call("pangkas-snapshot-cuaca", PangkasSnapshotCuaca).Daily()
}

func PantauGempa(ctx context.Context) error {
	_, err := actions.SinkronkanGempa(ctx)

	return err
}

func PangkasSnapshotCuaca(ctx context.Context) error {
	batas := date.Now(ctx).AddDate(0, 0, -retensiSnapshotCuacaHari)

	_, err := model.Query[models.SnapshotCuaca]().WhereLt("diambil_pada", batas).Delete(ctx)

	return err
}

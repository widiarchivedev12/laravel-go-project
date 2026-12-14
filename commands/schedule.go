package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	s.Call("pantau-gempa", PantauGempa).EveryFiveMinutes().WithoutOverlapping()
}

func PantauGempa(ctx context.Context) error {
	_, err := actions.SinkronkanGempa(ctx)

	return err
}

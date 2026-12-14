package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// ImporKurs loads JISDOR and Kurs transaksi history from Bank Indonesia.
type ImporKurs struct {
	hari int
}

func (*ImporKurs) Name() string { return "kurs:impor" }
func (*ImporKurs) Description() string {
	return "Import JISDOR and Kurs transaksi history from Bank Indonesia"
}

func (k *ImporKurs) Flags(flags *flag.FlagSet) {
	flags.IntVar(&k.hari, "hari", 730, "Number of days back to import")
}

func (k *ImporKurs) Run(ctx context.Context, c *console.Console) error {
	hariIni := date.Today(ctx)

	if err := actions.SinkronkanKurs(ctx, hariIni.AddDays(-k.hari), hariIni); err != nil {
		return err
	}

	jisdor, err := model.Query[models.Jisdor]().Count(ctx)
	if err != nil {
		return err
	}

	kurs, err := model.Query[models.KursTransaksi]().Count(ctx)
	if err != nil {
		return err
	}

	c.Successf("Imported %d JISDOR and %d kurs transaksi rows.", jisdor, kurs)

	return nil
}

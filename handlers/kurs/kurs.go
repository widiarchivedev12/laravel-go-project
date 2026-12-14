package kurs

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/bi"
	"app/models"
)

type terbaru struct {
	Sumber bi.SumberData `json:"sumber"`
	actions.Hasil[[]models.KursTransaksi]
}

type rentang struct {
	Dari   string `json:"dari"`
	Sampai string `json:"sampai"`
}

func Index(r *web.Request) *web.Response {
	hasil, err := actions.KursTerbaru(r)
	if errors.Is(err, actions.ErrSumberTidakTersedia) {
		return web.Abort(http.StatusServiceUnavailable)
	}

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(terbaru{Sumber: bi.Sumber, Hasil: hasil})
}

func Show(r *web.Request) *web.Response {
	mataUang := strings.ToUpper(r.PathValue("mata_uang"))
	if !slices.Contains(bi.MataUang, mataUang) {
		return web.Abort(http.StatusNotFound)
	}

	filter, err := bacaRentang(r)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.KursTransaksi]().WhereEq("mata_uang", mataUang)
	if filter.Dari != "" {
		query = query.WhereGe("tanggal", filter.Dari)
	}

	if filter.Sampai != "" {
		query = query.WhereLe("tanggal", filter.Sampai)
	}

	riwayat, err := query.OrderByDesc("tanggal").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"sumber": bi.Sumber, "data": riwayat})
}

// bacaRentang validates the dates itself: r.Query silently drops an optional parameter that fails a rule.
func bacaRentang(r *web.Request) (rentang, error) {
	filter, err := r.Query[rentang]()
	if err != nil {
		return rentang{}, err
	}

	galat, err := validation.Validate(r, &filter,
		rule.Field(&filter.Dari, rule.Date),
		rule.Field(&filter.Sampai, rule.Date, rule.Func(func(_ context.Context, field validation.Field) error {
			dari := field.Other("dari").String()
			if dari != "" && field.String() != "" && field.String() < dari {
				return field.Fail("The :attribute must be on or after dari.")
			}

			return nil
		})),
	)
	if err != nil {
		return rentang{}, err
	}

	if len(galat) > 0 {
		invalid := &web.InputError{Fields: galat}

		return rentang{}, &web.Error{Status: http.StatusBadRequest, Message: invalid.Error(), Err: invalid}
	}

	return filter, nil
}

package jisdor

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/bi"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	riwayat, err := model.Query[models.Jisdor]().
		OrderByDesc("tanggal").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"sumber": bi.Sumber, "data": riwayat})
}

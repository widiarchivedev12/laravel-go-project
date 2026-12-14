package gempa

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/bmkg"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	riwayat, err := model.Query[models.Gempa]().
		OrderByDesc("terjadi_pada").
		OrderByDesc("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"sumber": bmkg.Sumber, "data": riwayat})
}

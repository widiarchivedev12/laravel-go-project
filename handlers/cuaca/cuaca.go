package cuaca

import (
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/bmkg"
	"app/models"
)

type respons struct {
	Sumber bmkg.SumberData `json:"sumber"`
	actions.Hasil[models.PrakiraanCuaca]
}

func Show(r *web.Request) *web.Response {
	wilayah, err := model.Query[models.Wilayah]().WhereEq("kode", r.PathValue("kode")).First(r)
	if err != nil {
		return web.Fail(err)
	}

	hasil, err := actions.Cuaca(r, wilayah)
	if errors.Is(err, actions.ErrSumberTidakTersedia) {
		return web.Abort(http.StatusServiceUnavailable)
	}

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(respons{Sumber: bmkg.Sumber, Hasil: hasil})
}

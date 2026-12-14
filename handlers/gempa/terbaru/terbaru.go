package terbaru

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/bmkg"
	"app/models"
)

type respons struct {
	Sumber bmkg.SumberData `json:"sumber"`
	actions.Hasil[models.Gempa]
}

func Show(r *web.Request) *web.Response {
	hasil, err := actions.GempaTerbaru(r)
	if errors.Is(err, actions.ErrSumberTidakTersedia) {
		return web.Abort(http.StatusServiceUnavailable)
	}

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(respons{Sumber: bmkg.Sumber, Hasil: hasil})
}

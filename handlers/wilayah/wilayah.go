package wilayah

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var escapeLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type Filters struct {
	Q string `json:"q"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Q, rule.Required, rule.Min(3)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	pola := "%" + escapeLike.Replace(filters.Q) + "%"

	hasil, err := model.Query[models.Wilayah]().
		WhereGroup(func(q *model.Builder[models.Wilayah]) *model.Builder[models.Wilayah] {
			return q.WhereLike("nama", pola, false).
				OrWhereLike("kecamatan", pola, false).
				OrWhereLike("kota", pola, false)
		}).
		OrderBy("nama").
		OrderBy("kode").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": hasil})
}

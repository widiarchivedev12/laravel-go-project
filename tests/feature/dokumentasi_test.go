package feature_test

import (
	"testing"

	"go.laravel.com/config"

	"app/tests"
)

func TestBerandaMenampilkanDokumentasiAPI(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Dokumentasi").
		AssertProp("baseUrl", config.From(client.Context()).App.URL)
}

func TestBerandaMemberiNamaAPIPublik(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Dokumentasi").AssertProp("nama", "API Publik")
}

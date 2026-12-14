// Package bmkg wraps BMKG's open data and maps it to the application's own models.
package bmkg

import (
	"context"
	"time"

	"go.laravel.com/httpclient"

	"app/models"
)

type SumberData struct {
	Nama     string `json:"nama"`
	Atribusi string `json:"atribusi"`
}

var Sumber = SumberData{
	Nama:     "BMKG",
	Atribusi: "Data bersumber dari BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)",
}

const (
	gempaPath = "/DataMKG/TEWS/autogempa.json"
	cuacaPath = "/publik/prakiraan-cuaca"
)

type Client struct {
	data *httpclient.Client
	api  *httpclient.Client
}

func NewClient(dataURL, apiURL string) *Client {
	return &Client{
		data: configure(httpclient.BaseURL(dataURL)),
		api:  configure(httpclient.BaseURL(apiURL)),
	}
}

func configure(client *httpclient.Client) *httpclient.Client {
	return client.
		Timeout(5*time.Second).
		Retry(2, 200*time.Millisecond).
		TotalTimeout(8 * time.Second).
		AcceptJSON().
		EnsureSuccessful()
}

func (c *Client) GempaTerbaru(ctx context.Context) (models.Gempa, error) {
	payload, err := c.data.GetJSON[gempaPayload](ctx, gempaPath)
	if err != nil {
		return models.Gempa{}, err
	}

	return payload.toModel()
}

func (c *Client) Cuaca(ctx context.Context, kode string) (models.PrakiraanCuaca, error) {
	payload, err := c.api.QueryParam("adm4", kode).GetJSON[cuacaPayload](ctx, cuacaPath)
	if err != nil {
		return models.PrakiraanCuaca{}, err
	}

	return payload.toModel()
}

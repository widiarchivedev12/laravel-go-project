// Package bi wraps Bank Indonesia's exchange rate web service and maps it to the application's models.
package bi

import (
	"context"
	"errors"
	"net/url"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"

	"app/models"
)

type SumberData struct {
	Nama     string `json:"nama"`
	Atribusi string `json:"atribusi"`
}

var Sumber = SumberData{
	Nama:     "Bank Indonesia",
	Atribusi: "Data bersumber dari Bank Indonesia (www.bi.go.id). Proyek ini tidak berafiliasi dengan Bank Indonesia.",
}

var MataUang = []string{
	"USD", "EUR", "JPY", "SGD", "AUD", "GBP", "CNY", "MYR",
	"SAR", "HKD", "CHF", "CAD", "KRW", "THB", "NZD", "AED",
}

// ErrDiblokir means BI answered 200 with something other than a DataSet, which is how its firewall rejects a request.
var ErrDiblokir = errors.New("bi: respons bukan DataSet, kemungkinan diblokir firewall Bank Indonesia")

type Client struct {
	http *httpclient.Client
}

func NewClient(baseURL, userAgent string) *Client {
	return &Client{
		http: httpclient.BaseURL(baseURL).
			UserAgent(userAgent).
			Timeout(20*time.Second).
			Retry(2, 500*time.Millisecond).
			TotalTimeout(40 * time.Second).
			EnsureSuccessful(),
	}
}

func (c *Client) Jisdor(ctx context.Context, dari, sampai date.Date) ([]models.Jisdor, error) {
	body, err := c.post(ctx, "getSubKursJisdor3", url.Values{
		"mts":       {"USD"},
		"startDate": {dari.String()},
		"endDate":   {sampai.String()},
	})
	if err != nil {
		return nil, err
	}

	baris, err := uraiDataSet(body)
	if err != nil {
		return nil, err
	}

	return petakanJisdor(baris)
}

func (c *Client) KursTransaksi(ctx context.Context, mataUang string, dari, sampai date.Date) ([]models.KursTransaksi, error) {
	body, err := c.post(ctx, "getSubKursLokal3", url.Values{
		"mts":       {mataUang},
		"startdate": {dari.String()},
		"enddate":   {sampai.String()},
	})
	if err != nil {
		return nil, err
	}

	baris, err := uraiDataSet(body)
	if err != nil {
		return nil, err
	}

	return petakanKursTransaksi(baris)
}

func (c *Client) post(ctx context.Context, operasi string, form url.Values) (string, error) {
	res, err := c.http.Form(form).Post(ctx, "/wskursbi.asmx/"+operasi)
	if err != nil {
		return "", err
	}

	return res.Text(), nil
}

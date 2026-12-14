package bmkg

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"app/models"
)

type gempaPayload struct {
	Infogempa struct {
		Gempa *gempaItem `json:"gempa"`
	} `json:"Infogempa"`
}

type gempaItem struct {
	DateTime    string `json:"DateTime"`
	Coordinates string `json:"Coordinates"`
	Magnitude   string `json:"Magnitude"`
	Kedalaman   string `json:"Kedalaman"`
	Wilayah     string `json:"Wilayah"`
	Potensi     string `json:"Potensi"`
	Dirasakan   string `json:"Dirasakan"`
}

func (p gempaPayload) toModel() (models.Gempa, error) {
	item := p.Infogempa.Gempa
	if item == nil {
		return models.Gempa{}, errors.New("bmkg: respons tidak berisi gempa")
	}

	terjadiPada, err := time.Parse(time.RFC3339, item.DateTime)
	if err != nil {
		return models.Gempa{}, fmt.Errorf("bmkg: DateTime gempa tidak valid: %w", err)
	}

	lintang, bujur, err := parseKoordinat(item.Coordinates)
	if err != nil {
		return models.Gempa{}, err
	}

	magnitudo, err := strconv.ParseFloat(strings.TrimSpace(item.Magnitude), 64)
	if err != nil {
		return models.Gempa{}, fmt.Errorf("bmkg: Magnitude gempa tidak valid: %w", err)
	}

	kedalaman, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(item.Kedalaman, "km")), 64)
	if err != nil {
		return models.Gempa{}, fmt.Errorf("bmkg: Kedalaman gempa tidak valid: %w", err)
	}

	gempa := models.Gempa{
		TerjadiPada: terjadiPada.UTC(),
		Lintang:     lintang,
		Bujur:       bujur,
		Magnitudo:   magnitudo,
		KedalamanKm: kedalaman,
		Lokasi:      item.Wilayah,
		Potensi:     item.Potensi,
	}

	if dirasakan := strings.TrimSpace(item.Dirasakan); dirasakan != "" {
		gempa.Dirasakan = &dirasakan
	}

	return gempa, nil
}

func parseKoordinat(s string) (lintang, bujur float64, err error) {
	lat, lon, ok := strings.Cut(s, ",")
	if !ok {
		return 0, 0, fmt.Errorf("bmkg: Coordinates gempa tidak valid: %q", s)
	}

	if lintang, err = strconv.ParseFloat(strings.TrimSpace(lat), 64); err != nil {
		return 0, 0, fmt.Errorf("bmkg: Coordinates gempa tidak valid: %q", s)
	}

	if bujur, err = strconv.ParseFloat(strings.TrimSpace(lon), 64); err != nil {
		return 0, 0, fmt.Errorf("bmkg: Coordinates gempa tidak valid: %q", s)
	}

	return lintang, bujur, nil
}

package feature_test

import (
	"testing"
	"time"

	"app/tests"
)

func TestAPIMembatas30PermintaanPerMenitPerIP(t *testing.T) {
	client := tests.New(t)

	for range 30 {
		client.GetJSON("/api/version").AssertOK()
	}

	client.GetJSON("/api/version").AssertTooManyRequests()

	client.WithIP("203.0.113.7").GetJSON("/api/version").AssertOK()

	client.Travel(2 * time.Minute)
	client.GetJSON("/api/version").AssertOK()
}

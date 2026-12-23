package repository_test

import (
	"errors"
	"testing"

	"example.com/delivery/repository"
	"example.com/delivery/service"
)

func TestNewMemoryCopiesTariffs(t *testing.T) {
	src := map[string]service.DeliveryPricer{"custom": service.NewCourier()}
	r := repository.NewMemory(src)
	delete(src, "custom")
	if _, err := r.Find("custom"); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryFindMissingTariff(t *testing.T) {
	for name, tariffs := range map[string]map[string]service.DeliveryPricer{
		"empty":      {},
		"nil map":    nil,
		"nil tariff": {"pickup": nil},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := repository.NewMemory(tariffs).Find("pickup")
			if got != nil || !errors.Is(err, service.ErrUnknownTariff) {
				t.Fatalf("Find(pickup) = (%v, %v), want (nil, ErrUnknownTariff)", got, err)
			}
		})
	}
}

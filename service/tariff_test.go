package service_test

import (
	"errors"
	"example.com/delivery/model"
	"example.com/delivery/repository"
	"example.com/delivery/service"
	"strings"
	"testing"
)

func TestTariffs(t *testing.T) {
	calc := service.NewCalculator(repository.Default())
	for _, tc := range []struct {
		kind  string
		g, km int
		want  int64
		fail  error
	}{
		{"courier", 1, 100, 175000, nil}, {"pickup", 1000, 50, 37000, nil}, {"pickup", 1001, 1, 14500, nil}, {"express", 2000, 300, 970000, nil},
		{"express", 1, 301, 0, service.ErrDistanceTooLarge}, {"pickup", 1, 51, 0, service.ErrDistanceTooLarge}, {"courier", 1, 101, 0, service.ErrDistanceTooLarge},
		{"pickup", 0, 1, 0, service.ErrInvalidWeight}, {"express", -1, 0, 0, service.ErrInvalidWeight}, {"courier", 500, 0, 0, service.ErrInvalidDistance}, {"express", 10, -5, 0, service.ErrInvalidDistance}, {"unknown", 1, 1, 0, service.ErrUnknownTariff},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			got, err := calc.Calculate(model.Order{ID: "X11", Tariff: tc.kind, WeightGrams: tc.g, DistanceKM: tc.km})
			if got != tc.want || !errors.Is(err, tc.fail) {
				t.Fatalf("got %d %v", got, err)
			}
			if tc.fail != nil {
				var detail *service.OrderPriceError
				if !errors.As(err, &detail) || detail.OrderID != "X11" || detail.Tariff != tc.kind || !strings.Contains(err.Error(), tc.fail.Error()) {
					t.Fatal(err)
				}
			}
		})
	}
}
func TestIndependentRepository(t *testing.T) {
	src := map[string]service.DeliveryPricer{"custom": service.NewCourier()}
	r := repository.NewMemory(src)
	delete(src, "custom")
	if _, err := r.Find("custom"); err != nil {
		t.Fatal(err)
	}
}

func TestWeightRoundingAndSafePrice(t *testing.T) {
	c := service.NewCourier()
	for g, want := range map[int]int64{999: 28000, 1000: 28000, 1001: 33000} {
		got, err := c.Price(g, 2)
		if got != want || err != nil {
			t.Errorf("%d g → %d, %v", g, got, err)
		}
	}
	const max int64 = 1<<63 - 1
	c.BasePriceKopecks = max - c.PerKMKopecks - c.PerKGKopecks
	if got, err := c.Price(1000, 1); got != max || err != nil {
		t.Fatal(got, err)
	}
	if _, err := c.Price(1001, 1); !errors.Is(err, service.ErrPriceOverflow) {
		t.Fatal(err)
	}
	c.PerKMKopecks = max
	if _, err := c.Price(1, 2); !errors.Is(err, service.ErrPriceOverflow) {
		t.Fatal(err)
	}
	c.PerKGKopecks = -1
	if _, err := c.Price(1, 2); !errors.Is(err, service.ErrInvalidTariff) {
		t.Fatal(err)
	}
}

type fixedPrice int64

func (p fixedPrice) Price(int, int) (int64, error) { return int64(p), nil }

func TestIndependentTariff(t *testing.T) {
	repo := repository.NewMemory(map[string]service.DeliveryPricer{"flat": fixedPrice(4500)})
	result, err := service.NewCalculator(repo).Calculate(model.Order{ID: "test", Tariff: "flat", WeightGrams: 1, DistanceKM: 1})
	if result != 4500 || err != nil {
		t.Fatal(result, err)
	}
}

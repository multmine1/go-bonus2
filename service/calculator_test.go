package service_test

import (
	"errors"
	"strings"
	"testing"

	"example.com/delivery/model"
	"example.com/delivery/repository"
	"example.com/delivery/service"
)

func TestCalculatorTariffs(t *testing.T) {
	calc := service.NewCalculator(repository.Default())
	for _, tc := range []struct {
		name, tariff            string
		weightGrams, distanceKM int
		want                    int64
		wantErr                 error
	}{
		{"courier at limit", "courier", 1, 100, 175000, nil},
		{"pickup at limit", "pickup", 1000, 50, 37000, nil},
		{"pickup rounds up", "pickup", 1001, 1, 14500, nil},
		{"express at limit", "express", 2000, 300, 970000, nil},
		{"express over limit", "express", 1, 301, 0, service.ErrDistanceTooLarge},
		{"pickup over limit", "pickup", 1, 51, 0, service.ErrDistanceTooLarge},
		{"courier over limit", "courier", 1, 101, 0, service.ErrDistanceTooLarge},
		{"zero weight", "pickup", 0, 1, 0, service.ErrInvalidWeight},
		{"negative weight", "express", -1, 0, 0, service.ErrInvalidWeight},
		{"zero distance", "courier", 500, 0, 0, service.ErrInvalidDistance},
		{"negative distance", "express", 10, -5, 0, service.ErrInvalidDistance},
		{"unknown tariff", "unknown", 1, 1, 0, service.ErrUnknownTariff},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := calc.Calculate(model.Order{ID: "X11", Tariff: tc.tariff, WeightGrams: tc.weightGrams, DistanceKM: tc.distanceKM})
			if got != tc.want || !errors.Is(err, tc.wantErr) {
				t.Fatalf("Calculate() = (%d, %v), want (%d, %v)", got, err, tc.want, tc.wantErr)
			}
			if tc.wantErr == nil {
				return
			}
			var priceErr *service.OrderPriceError
			if !errors.As(err, &priceErr) || priceErr.OrderID != "X11" || priceErr.Tariff != tc.tariff {
				t.Fatalf("expected OrderPriceError for X11 and %s, got %v", tc.tariff, err)
			}
			for _, part := range []string{"X11", tc.tariff, tc.wantErr.Error()} {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q does not contain %q", err, part)
				}
			}
		})
	}
}

type fixedPrice int64

func (p fixedPrice) Price(int, int) (int64, error) { return int64(p), nil }

func TestCalculatorUsesCustomTariff(t *testing.T) {
	repo := repository.NewMemory(map[string]service.DeliveryPricer{"flat": fixedPrice(4500)})
	result, err := service.NewCalculator(repo).Calculate(model.Order{ID: "test", Tariff: "flat", WeightGrams: 1, DistanceKM: 1})
	if result != 4500 || err != nil {
		t.Fatalf("Calculate() = (%d, %v), want (4500, nil)", result, err)
	}
}

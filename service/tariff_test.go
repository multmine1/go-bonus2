package service_test

import (
	"errors"
	"math"
	"testing"

	"example.com/delivery/service"
)

func TestCourierRoundsWeightUp(t *testing.T) {
	courier := service.NewCourier()
	for grams, want := range map[int]int64{999: 28000, 1000: 28000, 1001: 33000} {
		got, err := courier.Price(grams, 2)
		if got != want || err != nil {
			t.Errorf("Price(%d, 2) = (%d, %v), want (%d, nil)", grams, got, err, want)
		}
	}
}

func TestCourierPriceOverflow(t *testing.T) {
	courier := service.NewCourier()
	courier.BasePriceKopecks = math.MaxInt64 - courier.PerKMKopecks - courier.PerKGKopecks
	if got, err := courier.Price(1000, 1); got != math.MaxInt64 || err != nil {
		t.Fatalf("Price(1000, 1) = (%d, %v), want (MaxInt64, nil)", got, err)
	}
	if _, err := courier.Price(1001, 1); !errors.Is(err, service.ErrPriceOverflow) {
		t.Errorf("extra kilogram: got %v, want ErrPriceOverflow", err)
	}
	courier.PerKMKopecks = math.MaxInt64
	if _, err := courier.Price(1, 2); !errors.Is(err, service.ErrPriceOverflow) {
		t.Errorf("distance charge: got %v, want ErrPriceOverflow", err)
	}
}

func TestCourierRejectsNegativeRate(t *testing.T) {
	courier := service.NewCourier()
	courier.PerKGKopecks = -1
	if _, err := courier.Price(1, 2); !errors.Is(err, service.ErrInvalidTariff) {
		t.Fatalf("Price() error = %v, want ErrInvalidTariff", err)
	}
}

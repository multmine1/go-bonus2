package service

import "math"

type DeliveryPricer interface {
	Price(weightGrams, distanceKM int) (int64, error)
}

type BaseTariff struct {
	BasePriceKopecks int64
	PerKMKopecks     int64
	MaxDistanceKM    int
}

func (b BaseTariff) validate(weightGrams, distanceKM int) error {
	switch {
	case weightGrams <= 0:
		return ErrInvalidWeight
	case distanceKM <= 0:
		return ErrInvalidDistance
	case distanceKM > b.MaxDistanceKM:
		return ErrDistanceTooLarge
	}
	return nil
}

func billableKilograms(weightGrams int) int64 {
	return int64((weightGrams-1)/1000) + 1
}

type Courier struct {
	BaseTariff
	PerKGKopecks int64
}

func NewCourier() Courier {
	return Courier{BaseTariff: BaseTariff{20_000, 1_500, 100}, PerKGKopecks: 5_000}
}

func (t Courier) Price(weightGrams, distanceKM int) (int64, error) {
	return t.cost(weightGrams, distanceKM, t.PerKGKopecks)
}

type Pickup struct {
	BaseTariff
	PerKGKopecks int64
}

func NewPickup() Pickup {
	return Pickup{BaseTariff: BaseTariff{10_000, 500, 50}, PerKGKopecks: 2_000}
}

func (t Pickup) Price(weightGrams, distanceKM int) (int64, error) {
	return t.cost(weightGrams, distanceKM, t.PerKGKopecks)
}

type Express struct {
	BaseTariff
	PerKGKopecks int64
}

func NewExpress() Express {
	return Express{BaseTariff: BaseTariff{50_000, 3_000, 300}, PerKGKopecks: 10_000}
}

func (t Express) Price(weightGrams, distanceKM int) (int64, error) {
	return t.cost(weightGrams, distanceKM, t.PerKGKopecks)
}

var (
	_ DeliveryPricer = Courier{}
	_ DeliveryPricer = Pickup{}
	_ DeliveryPricer = Express{}
)

func (b BaseTariff) cost(weightGrams, distanceKM int, perKG int64) (int64, error) {
	if err := b.validate(weightGrams, distanceKM); err != nil {
		return 0, err
	}
	if b.BasePriceKopecks < 0 || b.PerKMKopecks < 0 || perKG < 0 {
		return 0, ErrInvalidTariff
	}
	if b.PerKMKopecks > (math.MaxInt64-b.BasePriceKopecks)/int64(distanceKM) {
		return 0, ErrPriceOverflow
	}
	subtotal := b.BasePriceKopecks + b.PerKMKopecks*int64(distanceKM)
	kg := billableKilograms(weightGrams)
	if perKG > (math.MaxInt64-subtotal)/kg {
		return 0, ErrPriceOverflow
	}
	return subtotal + perKG*kg, nil
}

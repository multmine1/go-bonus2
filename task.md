# Starter СР-2

Реализуйте TODO в пакетах `service` и `repository`. Публичные имена и сигнатуры
менять нельзя: их использует преподавательский набор тестов.

```bash
go test ./...
go test -cover ./...
gofmt -w .
```

Перед сдачей опишите в этом README направление зависимостей между пакетами и
приведите итоговый процент покрытия бизнес-логики.

## TODO из исходников

[service/calculator.go](service/calculator.go)

- `Calculator.Calculate` — получите тариф, рассчитайте цену и оберните ошибку в OrderPriceError.

[service/pricer.go](service/pricer.go)

- `BaseTariff.validate` — проверьте вес, положительную дистанцию и максимальную дистанцию.
- `billableKilograms` — округлите граммы вверх до целого оплачиваемого килограмма.
- `Courier.Price` — реализуйте формулу тарифа.
- `Pickup.Price` — реализуйте формулу тарифа.
- `Express.Price` — реализуйте формулу тарифа.

[service/errors.go](service/errors.go)

- `OrderPriceError.Error` — добавьте контекст заказа и тарифа, не теряя причину.
- `OrderPriceError.Unwrap` — верните исходную причину.

[repository/memory.go](repository/memory.go)

- `Memory.Find` — верните тариф или ошибку, сохраняющую ErrUnknownTariff через %w.

# lib-apperr

[![CI](https://github.com/selfshop-dev/lib-apperr/actions/workflows/ci.yml/badge.svg)](https://github.com/selfshop-dev/lib-apperr/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/selfshop-dev/lib-apperr/branch/main/graph/badge.svg)](https://codecov.io/gh/selfshop-dev/lib-apperr)
[![Go Report Card](https://goreportcard.com/badge/github.com/selfshop-dev/lib-apperr)](https://goreportcard.com/report/github.com/selfshop-dev/lib-apperr)
[![Go version](https://img.shields.io/github/go-mod/go-version/selfshop-dev/lib-apperr)](go.mod)
[![License](https://img.shields.io/github/license/selfshop-dev/lib-apperr)](LICENSE)

Семантическая классификация доменных ошибок для Go-сервисов. Без привязки к транспорту. Проект организации [selfshop-dev](https://github.com/selfshop-dev).

### Installation

```bash
go get -u github.com/selfshop-dev/lib-apperr
```

## Overview

Стандартные Go-ошибки не несут семантики. HTTP-обработчик не может принципиально отличить «пользователь не найден» от «база данных недоступна» без разбора строки сообщения. `lib-apperr` решает это через тип `Kind` — стабильную, транспорт-независимую классификацию, которая управляет маппингом HTTP-статусов, выбором уровня логирования и решениями о повторных попытках.

```go
// Доменный слой — без HTTP-зависимостей
if errors.Is(err, sql.ErrNoRows) {
    return apperr.Wrap(err, apperr.KindNotFound, "user not found")
}

// Транспортный слой — маппинг Kind → HTTP статус
if ae, ok := apperr.As(err); ok {
    status := kindToStatus(ae.Kind) // 404, 503, 500 …
}
```

### Быстрый старт

```go
import apperr "github.com/selfshop-dev/lib-apperr"

// Создать ошибку
return apperr.NotFound("user", id)

// Обернуть существующую
return apperr.Wrap(err, apperr.KindUnavailable, "postgres unreachable")

// Проверить в обработчике
if apperr.IsKind(err, apperr.KindNotFound) {
    return cached
}
```

## Kind

`Kind` — семантическая классификация ошибки. Значения — часть публичного API-контракта: их строковое представление появляется в логах и ответах внешним системам. Переименование или удаление `Kind` — breaking change.

| Kind | Строка | HTTP | Retryable |
|---|---|---|---|
| `KindInternal` | `internal` | 500 | — |
| `KindUnknown` | `unknown` | 500 | — |
| `KindNotFound` | `not_found` | 404 | — |
| `KindUnauthorized` | `unauthorized` | 401 | — |
| `KindForbidden` | `forbidden` | 403 | — |
| `KindConflict` | `conflict` | 409 | — |
| `KindUnprocessable` | `unprocessable` | 422 | — |
| `KindUnavailable` | `unavailable` | 503 | ✓ |
| `KindTimeout` | `timeout` | 504 | ✓ |

`KindInternal` — zero value, безопасный дефолт → HTTP 500.

## Билдеры

Все конструкторы принимают уже готовый `Kind` и возвращают `*Error`. Для каждого Builder'а есть `f`-вариант с `fmt.Sprintf`.

```go
apperr.NotFound("user", id) // not_found: user 42 not found
apperr.Unauthorized("bad token")
apperr.Forbidden("no access")
apperr.Conflict("email taken")
apperr.Unprocessable("bad payload")
apperr.Unavailable("postgres") // unavailable: postgres is temporarily unavailable
apperr.Timeout("db.Query")     // timeout: db.Query timed out
apperr.Internal("invariant violated")

// Обёртка существующей ошибки
apperr.Wrap(err, apperr.KindUnavailable, "db unavailable")
apperr.Wrapf(err, apperr.KindInternal, "process order %d", id)
apperr.WrapOp(err, apperr.KindNotFound, "UserRepo.FindByID", "user not found")

// Конфликт с указанием поля — для ответов с полевыми деталями
apperr.ConflictField("email", "already registered")
```

## Декораторы

`With*`-методы мутируют получатель и возвращают его же. Вызывать только во время конструирования, в одной горутине — не после передачи ошибки в другую горутину.

```go
apperr.NotFound("order", id).
    WithOp("OrderService.Find") // появится первым в Error(): "OrderService.Find: not_found: …"

apperr.Internal("unexpected nil").
    WithOp("PaymentService.Charge").
    WithStack() // захватить стек — только на неожиданных путях

apperr.Conflict("email taken").
    WithValidation(c.Validation()) // прикрепить полевые ошибки из lib-validation

apperr.Internal("debug info").
    WithMetaPair("user_id", id).
    WithMetaPair("order_id", oid) // произвольные метаданные
```

## Инспекция

Несколько способов проверить ошибку в транспортном или сервисном слое.

```go
// Развернуть *Error из цепочки
ae, ok := apperr.As(err) // (*Error, bool)

// Получить Kind без развёртки
apperr.KindOf(err) // Kind или KindUnknown для не-apperr ошибок

// Проверить конкретный Kind
apperr.IsKind(err, apperr.KindNotFound)

// Решение о повторной попытке
apperr.KindOf(err).Retryable() // true для KindUnavailable и KindTimeout

// Проверить наличие *Error без инспекции
apperr.Is(err)
```

## Интеграция с lib-validation

`WithValidation` позволяет прикрепить полевые ошибки из `lib-validation` к доменной ошибке. Транспортный слой может затем сериализовать их в теле ответа.

```go
c := validation.NewCollector("invalid request")
c.Check(false, validation.Required("title"))
c.Check(false, validation.TooLong("description", 500))

return apperr.Unprocessable("bad payload").WithValidation(c.Validation())

// На стороне обработчика:
if ae, ok := apperr.As(err); ok {
    if ve := ae.Validation(); ve != nil {
        // ve.Fields — все полевые ошибки для сериализации в ответ
    }
}
```

Для случая конфликта по конкретному полю доступен сокращённый вариант через `ConflictField`.

## Stack Traces

Захват стека вызовов — opt-in через `WithStack`. `runtime.Callers` стоит ~470 нс и выделяет память, поэтому стек используется только на по-настоящему неожиданных путях.

```go
// Хорошо — неожиданный сбой
return apperr.Internal("unexpected nil pointer").
    WithOp("PaymentService.Charge").
    WithStack()

// Плохо — рутинный not_found: стек добавляет стоимость без пользы
return apperr.NotFound("user", id).WithStack()
```

Для форматирования захваченного стека в читаемую строку используется `apperr.FormatStack(e.Stack())`.

## Лицензия

[`MIT`](LICENSE) © 2026-present [`selfshop-dev`](https://github.com/selfshop-dev)
# lib-apperr

[![CI](https://github.com/selfshop-dev/lib-apperr/actions/workflows/ci.yml/badge.svg)](https://github.com/selfshop-dev/lib-apperr/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/selfshop-dev/lib-apperr/branch/main/graph/badge.svg)](https://codecov.io/gh/selfshop-dev/lib-apperr)
[![Go Report Card](https://goreportcard.com/badge/github.com/selfshop-dev/lib-apperr)](https://goreportcard.com/report/github.com/selfshop-dev/lib-apperr)
[![Go version](https://img.shields.io/github/go-mod/go-version/selfshop-dev/lib-apperr)](go.mod)
[![License](https://img.shields.io/github/license/selfshop-dev/lib-apperr)](LICENSE)

Semantic classification of domain errors for Go services. Transport-agnostic. A project by [selfshop-dev](https://github.com/selfshop-dev).

### Installation

```bash
go get -u github.com/selfshop-dev/lib-apperr
```

## Overview

Standard Go errors carry no semantics. An HTTP handler cannot meaningfully distinguish "user not found" from "database unavailable" without parsing the error message string. `lib-apperr` solves this with the `Kind` type — a stable, transport-agnostic classification that drives HTTP status mapping, log level selection, and retry decisions.

```go
// Domain layer — no HTTP dependencies
if errors.Is(err, sql.ErrNoRows) {
    return apperr.Wrap(err, apperr.KindNotFound, "user not found")
}

// Transport layer — map Kind to HTTP status
if ae, ok := apperr.As(err); ok {
    status := kindToStatus(ae.Kind) // 404, 503, 500 …
}
```

### Quick Start

```go
import apperr "github.com/selfshop-dev/lib-apperr"

// Create an error
return apperr.NotFound("user", id)

// Wrap an existing error
return apperr.Wrap(err, apperr.KindUnavailable, "postgres unreachable")

// Check in a handler
if apperr.IsKind(err, apperr.KindNotFound) {
    return cached
}
```

## Kind

`Kind` is the semantic classification of an error. Values are part of the public API contract: their string representation appears in logs and responses to external systems. Renaming or removing a `Kind` is a breaking change.

| Kind | String | HTTP | Retryable |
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

`KindInternal` is the zero value — a safe default → HTTP 500.

## Builders

All constructors accept a `Kind` and return `*Error`. Each builder has an `f`-variant using `fmt.Sprintf`.

```go
apperr.NotFound("user", id)    // not_found: user 42 not found
apperr.Unauthorized("bad token")
apperr.Forbidden("no access")
apperr.Conflict("email taken")
apperr.Unprocessable("bad payload")
apperr.Unavailable("postgres") // unavailable: postgres is temporarily unavailable
apperr.Timeout("db.Query")     // timeout: db.Query timed out
apperr.Internal("invariant violated")

// Wrap an existing error
apperr.Wrap(err, apperr.KindUnavailable, "db unavailable")
apperr.Wrapf(err, apperr.KindInternal, "process order %d", id)
apperr.WrapOp(err, apperr.KindNotFound, "UserRepo.FindByID", "user not found")

// Conflict with a specific field — for responses with field-level details
apperr.ConflictField("email", "already registered")
```

## Decorators

`With*` methods mutate the receiver and return it. Call only during construction, in a single goroutine — not after the error has been passed to another goroutine.

```go
apperr.NotFound("order", id).
    WithOp("OrderService.Find") // appears first in Error(): "OrderService.Find: not_found: …"

apperr.Internal("unexpected nil").
    WithOp("PaymentService.Charge").
    WithStack() // capture stack — only on truly unexpected paths

apperr.Conflict("email taken").
    WithValidation(c.Validation()) // attach field errors from lib-validation

apperr.Internal("debug info").
    WithMetaPair("user_id", id).
    WithMetaPair("order_id", oid) // arbitrary metadata
```

## Inspection

Several ways to inspect an error in the transport or service layer.

```go
// Unwrap *Error from the chain
ae, ok := apperr.As(err) // (*Error, bool)

// Get Kind without unwrapping
apperr.KindOf(err) // Kind, or KindUnknown for non-apperr errors

// Check a specific Kind
apperr.IsKind(err, apperr.KindNotFound)

// Retry decision
apperr.KindOf(err).Retryable() // true for KindUnavailable and KindTimeout

// Check for *Error without inspection
apperr.Is(err)
```

## Integration with lib-validation

`WithValidation` attaches field-level errors from `lib-validation` to a domain error. The transport layer can then serialize them into the response body.

```go
c := validation.NewCollector("invalid request")
c.Check(false, validation.Required("title"))
c.Check(false, validation.TooLong("description", 500))

return apperr.Unprocessable("bad payload").WithValidation(c.Validation())

// On the handler side:
if ae, ok := apperr.As(err); ok {
    if ve := ae.Validation(); ve != nil {
        // ve.Fields — all field errors for serialization into the response
    }
}
```

For single-field conflicts, a shorthand is available via `ConflictField`.

## Stack Traces

Stack capture is opt-in via `WithStack`. `runtime.Callers` costs ~470 ns and allocates memory, so stacks should only be used on truly unexpected paths.

```go
// Good — unexpected failure
return apperr.Internal("unexpected nil pointer").
    WithOp("PaymentService.Charge").
    WithStack()

// Bad — routine not_found: stack adds cost with no benefit
return apperr.NotFound("user", id).WithStack()
```

Use `apperr.FormatStack(e.Stack())` to format a captured stack into a readable string.

## License

[`MIT`](LICENSE) © 2026-present [`selfshop-dev`](https://github.com/selfshop-dev)
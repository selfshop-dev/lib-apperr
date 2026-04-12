package apperr_test

import (
	"errors"
	"fmt"

	apperr "github.com/selfshop-dev/lib-apperr"
	validation "github.com/selfshop-dev/lib-validation"
)

// ExampleNotFound demonstrates constructing a not-found error and
// inspecting it with As.
func ExampleNotFound() {
	err := apperr.NotFound("user", 42)

	if ae, ok := apperr.As(err); ok {
		fmt.Println(ae.Kind)
		fmt.Println(ae.Message)
	}

	// Output:
	// not_found
	// user 42 not found
}

// ExampleWrap demonstrates wrapping a low-level cause and traversing the
// chain with [errors.Is].
func ExampleWrap() {
	sentinel := errors.New("sql: no rows")
	err := apperr.Wrap(sentinel, apperr.KindNotFound, "user not found")

	fmt.Println(err)
	fmt.Println(errors.Is(err, sentinel))

	// Output:
	// not_found: user not found: sql: no rows
	// true
}

// ExampleError_WithOp demonstrates attaching an operation name for
// structured logging and error traces.
func ExampleError_WithOp() {
	err := apperr.NotFound("order", 99).
		WithOp("OrderService.Find")

	fmt.Println(err)

	// Output:
	// OrderService.Find: not_found: order 99 not found
}

// ExampleConflictField demonstrates a conflict error with a named field
// — used when the response layer needs to surface which field caused the conflict.
func ExampleConflictField() {
	err := apperr.ConflictField("email", "already registered")

	if ae, ok := apperr.As(err); ok {
		fmt.Println(ae.Kind)
		if ve := ae.Validation(); ve != nil {
			if fe, ok := ve.First("email"); ok {
				fmt.Println(fe.Code)
				fmt.Println(fe.Message)
			}
		}
	}

	// Output:
	// conflict
	// conflict
	// already registered
}

// ExampleKindOf demonstrates mapping an error from an error chain to its Kind —
// the typical pattern in HTTP middleware.
func ExampleKindOf() {
	err := fmt.Errorf("handler: %w", apperr.NotFound("item", 5))

	fmt.Println(apperr.KindOf(err))
	fmt.Println(apperr.KindOf(errors.New("plain")))

	// Output:
	// not_found
	// unknown
}

// ExampleIsKind demonstrates a targeted Kind check without unwrapping manually.
func ExampleIsKind() {
	err := apperr.Unavailable("postgres")

	fmt.Println(apperr.IsKind(err, apperr.KindUnavailable))
	fmt.Println(apperr.IsKind(err, apperr.KindNotFound))
	fmt.Println(apperr.KindOf(err).Retryable())

	// Output:
	// true
	// false
	// true
}

// ExampleError_WithValidation demonstrates attaching structured field errors
// to a domain error — used for Unprocessable responses with per-field detail.
func ExampleError_WithValidation() {
	c := validation.NewCollector("invalid request")
	c.Check(false, validation.Required("title"))
	c.Check(false, validation.TooLong("description", 500))

	err := apperr.Unprocessable("bad payload").WithValidation(c.Validation())

	if ae, ok := apperr.As(err); ok {
		fmt.Println(ae.Kind)
		if ve := ae.Validation(); ve != nil {
			for _, fe := range ve.Fields {
				fmt.Printf("  %s: [%s] %s\n", fe.Field, fe.Code, fe.Message)
			}
		}
	}

	// Output:
	// unprocessable
	//   title: [required] title is required
	//   description: [too_long] description must not exceed 500 characters
}

func ExampleError_WithStack() {
	err := apperr.Internal("invariant violated").
		WithOp("PaymentService.Charge").
		WithStack()

	if ae, ok := apperr.As(err); ok {
		stack := apperr.FormatStack(ae.Stack())
		fmt.Println(len(stack) > 0)
	}

	// Output:
	// true
}

// ExampleKind_Retryable demonstrates checking whether a Kind warrants a retry.
func ExampleKind_Retryable() {
	fmt.Println(apperr.KindUnavailable.Retryable())
	fmt.Println(apperr.KindTimeout.Retryable())
	fmt.Println(apperr.KindNotFound.Retryable())

	// Output:
	// true
	// true
	// false
}

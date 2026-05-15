# ssm - Simple State Machine for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/karolusz/ssm.svg)](https://pkg.go.dev/github.com/karolusz/ssm)
[![Go Report Card](https://goreportcard.com/badge/github.com/karolusz/ssm)](https://goreportcard.com/report/github.com/karolusz/ssm)

A minimal, generic state machine library for Go. Zero dependencies. Two type-safe modes: simple transitions and event-driven.

SSM is a **decision engine, not an execution engine**. It validates whether a transition is legal and reports what would happen. It does not mutate your entities or execute side effects — that's the caller's responsibility.

```
go get github.com/karolusz/ssm
```

## Simple Mode

When the caller knows the target state directly.

```go
type OrderStatus string

const (
    Created   OrderStatus = "created"
    Paid      OrderStatus = "paid"
    Shipped   OrderStatus = "shipped"
    Delivered OrderStatus = "delivered"
    Cancelled OrderStatus = "cancelled"
)

type Order struct {
    ID     string
    Status OrderStatus
}

sm, err := ssm.New(
    func(o Order) OrderStatus { return o.Status },
    []ssm.Transition[Order, OrderStatus]{
        {From: Created, To: Paid},
        {From: Created, To: Cancelled},
        {From: Paid, To: Shipped},
        {From: Paid, To: Cancelled},
        {From: Shipped, To: Delivered},
    },
)

order := Order{ID: "123", Status: Created}

err := sm.Can(order, Paid)       // nil — transition allowed
err := sm.Can(order, Delivered)  // error — no transition from created to delivered

// The caller mutates and persists
order.Status = Paid
repo.Save(order)
```

## Event Mode

When transitions are triggered by named events. The SM resolves the target state.

```go
type Event string

const (
    Submit  Event = "submit"
    Approve Event = "approve"
    Reject  Event = "reject"
)

sm, err := ssm.NewWithEvents(
    func(p Payment) Status { return p.Status },
    []ssm.EventTransition[Payment, Event, Status]{
        {On: Submit,  From: Pending, To: Pending},   // self-transition
        {On: Approve, From: Pending, To: Approved},
        {On: Reject,  From: Pending, To: Rejected},
    },
)

result, err := sm.Can(payment, Approve)
// result.From = Pending, result.To = Approved, result.Event = Approve

// Self-transition detection
result, err := sm.Can(payment, Submit)
result.Reentry() // true

// What events are available?
sm.AvailableEvents(Pending) // [submit, approve, reject]
```

## Guards

Guards are functions that conditionally allow or block a transition.

```go
maxRetries := func(p Payment) error {
    if p.RetryCount >= 3 {
        return fmt.Errorf("max retries exceeded")
    }
    return nil
}

ssm.Transition[Payment, Status]{
    From: Retry, To: Retry, Guard: maxRetries,
}
```

Compose guards with combinators:

```go
ssm.All(guard1, guard2)  // all must pass
ssm.Any(guard1, guard2)  // at least one must pass
ssm.Not(guard1)          // negate
```

## Error Handling

All transition failures wrap `ErrTransitionDenied` for generic checks:

```go
if errors.Is(err, ssm.ErrTransitionDenied) {
    // any transition failure
}
```

Use `errors.As` to extract details:

```go
// Simple mode
var notFound ssm.ErrTransitionNotFound[OrderStatus]
if errors.As(err, &notFound) {
    fmt.Printf("no transition from %v to %v", notFound.From, notFound.To)
}

// Event mode
var notPermitted ssm.ErrEventNotPermitted[Event, Status]
if errors.As(err, &notPermitted) {
    fmt.Printf("event %v not permitted in state %v", notPermitted.Event, notPermitted.State)
}
```

## Design Choices

- **Pure validation** — the SM checks if a transition is legal and returns. It does not mutate entity state, execute side effects, or manage persistence. This keeps it composable with any execution pattern (transactions, event sourcing, CQRS).
- **Immutable after construction** — both machine types are safe for concurrent use without locking.
- **Struct literal configuration** — no builders, no method chaining. Transitions are plain Go structs: explicit, composable, easy to generate programmatically.
- **Zero dependencies** — stdlib only, including tests.

## License

MIT

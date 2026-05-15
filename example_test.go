package ssm_test

import (
	"fmt"

	"github.com/karolusz/ssm"
)

type OrderStatus string

const (
	OrderCreated   OrderStatus = "created"
	OrderPaid      OrderStatus = "paid"
	OrderShipped   OrderStatus = "shipped"
	OrderDelivered OrderStatus = "delivered"
	OrderCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID     string
	Status OrderStatus
}

func ExampleNew() {
	sm, err := ssm.New(
		func(o Order) OrderStatus { return o.Status },
		[]ssm.Transition[Order, OrderStatus]{
			{From: OrderCreated, To: OrderPaid},
			{From: OrderCreated, To: OrderCancelled},
			{From: OrderPaid, To: OrderShipped},
			{From: OrderPaid, To: OrderCancelled},
			{From: OrderShipped, To: OrderDelivered},
		},
	)
	if err != nil {
		panic(err)
	}

	order := Order{ID: "123", Status: OrderCreated}

	// Check if a transition is allowed
	err = sm.Can(order, OrderPaid)
	fmt.Println("created -> paid:", err)

	// Check an illegal transition
	err = sm.Can(order, OrderDelivered)
	fmt.Println("created -> delivered:", err)

	// Output:
	// created -> paid: <nil>
	// created -> delivered: transition denied: transition not found: created -> delivered
}

type PaymentEvent string

const (
	EventSubmit  PaymentEvent = "submit"
	EventApprove PaymentEvent = "approve"
	EventReject  PaymentEvent = "reject"
)

type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentApproved PaymentStatus = "approved"
	PaymentRejected PaymentStatus = "rejected"
)

type Payment struct {
	Status PaymentStatus
}

func ExampleNewWithEvents() {
	sm, err := ssm.NewWithEvents(
		func(p Payment) PaymentStatus { return p.Status },
		[]ssm.EventTransition[Payment, PaymentEvent, PaymentStatus]{
			{On: EventSubmit, From: PaymentPending, To: PaymentPending},
			{On: EventApprove, From: PaymentPending, To: PaymentApproved},
			{On: EventReject, From: PaymentPending, To: PaymentRejected},
		},
	)
	if err != nil {
		panic(err)
	}

	payment := Payment{Status: PaymentPending}

	// Fire an event — the SM resolves the target state
	result, err := sm.Can(payment, EventApprove)
	fmt.Printf("approve: %s -> %s (err: %v)\n", result.From, result.To, err)

	// Self-transition detection
	result, err = sm.Can(payment, EventSubmit)
	fmt.Printf("submit: reentry=%v (err: %v)\n", result.Reentry(), err)

	// Event not permitted in current state
	approved := Payment{Status: PaymentApproved}
	_, err = sm.Can(approved, EventApprove)
	fmt.Println("approve when approved:", err)

	// Output:
	// approve: pending -> approved (err: <nil>)
	// submit: reentry=true (err: <nil>)
	// approve when approved: transition denied: event approve not permitted in state approved
}

func ExampleAll() {
	minAmount := func(o Order) error {
		if o.ID == "" {
			return fmt.Errorf("order ID is required")
		}
		return nil
	}
	isNotCancelled := func(o Order) error {
		if o.Status == OrderCancelled {
			return fmt.Errorf("order is cancelled")
		}
		return nil
	}

	combined := ssm.All(minAmount, isNotCancelled)

	err := combined(Order{ID: "123", Status: OrderCreated})
	fmt.Println("valid order:", err)

	err = combined(Order{ID: "", Status: OrderCreated})
	fmt.Println("missing ID:", err)

	// Output:
	// valid order: <nil>
	// missing ID: order ID is required
}

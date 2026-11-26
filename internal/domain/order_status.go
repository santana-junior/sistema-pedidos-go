package domain

import (
	"encoding/json"
	"fmt"
)

type OrderStatus int

const (
	WaitingPayment OrderStatus = iota + 1
	Paid
	Shipped
	Delivered
	Canceled
)

func (s OrderStatus) String() string {
	switch s {
	case WaitingPayment:
		return "WAITING_PAYMENT"
	case Paid:
		return "PAID"
	case Shipped:
		return "SHIPPED"
	case Delivered:
		return "DELIVERED"
	case Canceled:
		return "CANCELED"
	default:
		return "UNKNOWN"
	}
}

func ParseOrderStatus(code int) (OrderStatus, error) {
	s := OrderStatus(code)
	if s < WaitingPayment || s > Canceled {
		return 0, fmt.Errorf("invalid order status code: %d", code)
	}
	return s, nil
}

func (s OrderStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

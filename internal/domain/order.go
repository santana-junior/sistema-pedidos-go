package domain

import (
	"encoding/json"
	"time"
)

type OrderItem struct {
	Product  Product `json:"product"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

func (i OrderItem) SubTotal() float64 {
	return i.Price * float64(i.Quantity)
}

type Order struct {
	ID          int64       `json:"id"`
	Moment      time.Time   `json:"moment"`
	OrderStatus OrderStatus `json:"orderStatus"`
	Client      User        `json:"client"`
	Items       []OrderItem `json:"items"`
}

func (o Order) Total() float64 {
	var total float64
	for _, item := range o.Items {
		total += item.SubTotal()
	}
	return total
}

func (o Order) MarshalJSON() ([]byte, error) {
	type Alias Order
	return json.Marshal(&struct {
		Alias
		Total float64 `json:"total"`
	}{
		Alias: (Alias)(o),
		Total: o.Total(),
	})
}

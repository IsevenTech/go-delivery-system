package model

type Order struct {
	ID             int    `json:"id"`
	Customer       string `json:"customer"`
	Address        string `json:"address"`
	Status         string `json:"status"`
	DeliveryPerson string `json:"delivery_person"`
	PaymentMethod  string `json:"payment_method"`
	PaymentStatus  string `json:"payment_status"`
	AmountCents    int    `json:"amount_cents"`
}

package domain

import "github.com/jackc/pgx/v5/pgtype"

type Register struct {
	Email    string      `json:"email" validate:"required,email,max=100"`
	Password string      `json:"password" validate:"required,min=8,max=32"`
	FullName string      `json:"full_name" validate:"required,min=3,max=50"`
	Phone    pgtype.Text `json:"string" validate:"omitempty,e164"`
}

type Login struct {
	Email    string `json:"email" validate:"required,email,max=100"`
	Password string `json:"password" validate:"required,min=8,max=32"`
}

type AddCartItem struct {
	ProductId int `json:"product_id" validate:"required"`
	Quantity  int `json:"quantity" validate:"required"`
}

type UpdateCartItem struct {
	Quantity int `json:"quantity" validate:"required"`
}

type Checkout struct {
	ShippingAddress string `json:"shipping_address"`
	Notes           string `json:"notes,omitempty"`
}

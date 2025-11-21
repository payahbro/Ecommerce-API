package domain

import "time"

// Info for Response Body
type Info struct {
	MSG string `json:"msg"`
}

// ValidateError for Response Body
type ValidateError struct {
	Message string            `json:"msg"`
	Error   map[string]string `json:"error"`
}

// LoginResponse for Response Body
type LoginResponse struct {
	Message string `json:"msg"`
	Token   string `json:"token"`
}

// Categories for Response Body
type Categories struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// Product for Response Body
type Product struct {
	ID            int32      `json:"id"`
	Name          string     `json:"name"`
	Description   string     `json:"description"`
	Slug          string     `json:"slug"`
	Price         int64      `json:"price"`
	StockQuantity int32      `json:"stock_quantity"`
	SKU           string     `json:"sku"`
	Categories    Categories `json:"categories"`
	ImageURL      string     `json:"image_url"`
}

type Pagination struct {
	NextCursor int32 `json:"next_cursor"`
	HasNext    bool  `json:"has_next"`
}

type ProductList struct {
	Product    []Product  `json:"product"`
	Pagination Pagination `json:"pagination"`
}

// Cart for response body

type CartItem struct {
	Products   Product `json:"products"`
	Quantity   int32   `json:"quantity"`
	UnitPrice  int64   `json:"unit_price"`
	TotalPrice int32   `json:"total_price"`
}
type Cart struct {
	CartId      int32      `json:"cart_id"`
	Items       []CartItem `json:"items"`
	TotalAmount int64      `json:"total_amount"`
}

type CheckoutResponse struct {
	OrderID         int32     `json:"order_id"`
	OrderNumber     string    `json:"order_number"`
	Status          string    `json:"status"`
	TotalAmount     int64     `json:"total_amount"`
	ShippingAddress string    `json:"shipping_address"`
	CreatedAt       time.Time `json:"created_at"`
}

type OrderResponse struct {
	ID              int32     `json:"id"`
	OrderNumber     string    `json:"order_number"`
	Status          string    `json:"status"`
	TotalAmount     int64     `json:"total_amount"`
	ShippingAddress string    `json:"shipping_address"`
	CreatedAt       time.Time `json:"created_at"`
}

type ItemResponse struct {
	ProductID   int32  `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    int32  `json:"quantity"`
	UnitPrice   int64  `json:"unit_price"`
	TotalPrice  int64  `json:"total_price"`
}

type OrderDetailResponse struct {
	ID              int32          `json:"id"`
	OrderNumber     string         `json:"order_number"`
	Status          string         `json:"status"`
	TotalAmount     int64          `json:"total_amount"`
	ShippingAddress string         `json:"shipping_address"`
	Notes           string         `json:"notes,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	Items           []ItemResponse `json:"items"`
}

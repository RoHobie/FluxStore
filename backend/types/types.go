package types

import (
	"time"
)

type Role string
type OrderStatus string

const (
	RoleAdmin    Role = "admin"
	RoleCustomer Role = "customer"

	StatusPending   OrderStatus = "pending"
	StatusConfirmed OrderStatus = "confirmed"
	StatusShipped   OrderStatus = "shipped"
	StatusDelivered OrderStatus = "delivered"
	StatusCancelled OrderStatus = "cancelled"
)

// ── Users ────────────────────────────────────────────────────────────────────

type User struct {
	ID        string    `db:"id"         json:"id"`
	Email     string    `db:"email"      json:"email"`
	Password  string    `db:"password"   json:"-"`
	Name      string    `db:"name"       json:"name"`
	Role      Role      `db:"role"       json:"role"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type RegisterRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Name     string `json:"name"     validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// ── Categories ───────────────────────────────────────────────────────────────

type Category struct {
	ID   int    `db:"id"   json:"id"`
	Name string `db:"name" json:"name"`
	Slug string `db:"slug" json:"slug"`
}

// ── Products ─────────────────────────────────────────────────────────────────

type Product struct {
	ID          string    `db:"id"          json:"id"`
	Name        string    `db:"name"        json:"name"`
	Description string    `db:"description" json:"description"`
	Price       float64   `db:"price"       json:"price"`
	Stock       int       `db:"stock"       json:"stock"`
	CategoryID  *int      `db:"category_id" json:"category_id"`
	Category    *Category `db:"-"           json:"category,omitempty"`
	CreatedAt   time.Time `db:"created_at"  json:"created_at"`
}

type CreateProductRequest struct {
	Name        string  `json:"name"        validate:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price"       validate:"required,gt=0"`
	Stock       int     `json:"stock"       validate:"gte=0"`
	CategoryID  *int    `json:"category_id"`
}

type UpdateProductRequest struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Price       *float64 `json:"price"  validate:"omitempty,gt=0"`
	Stock       *int     `json:"stock"  validate:"omitempty,gte=0"`
	CategoryID  *int     `json:"category_id"`
}

type ProductFilter struct {
	CategoryID *int
	MinPrice   *float64
	MaxPrice   *float64
	Search     string
	Page       int
	Limit      int
}

type PaginatedProducts struct {
	Products []Product `json:"products"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	Limit    int       `json:"limit"`
	Pages    int       `json:"pages"`
}

// ── Cart (Redis-backed) ───────────────────────────────────────────────────────

type CartItem struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
}

type Cart struct {
	UserID string     `json:"user_id"`
	Items  []CartItem `json:"items"`
	Total  float64    `json:"total"`
}

type AddToCartRequest struct {
	ProductID string `json:"product_id" validate:"required,uuid"`
	Quantity  int    `json:"quantity"   validate:"required,gt=0"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" validate:"required,gt=0"`
}

// ── Orders ────────────────────────────────────────────────────────────────────

type Order struct {
	ID        string      `db:"id"         json:"id"`
	UserID    string      `db:"user_id"    json:"user_id"`
	Status    OrderStatus `db:"status"     json:"status"`
	Total     float64     `db:"total"      json:"total"`
	CreatedAt time.Time   `db:"created_at" json:"created_at"`
	Items     []OrderItem `db:"-"          json:"items,omitempty"`
}

type OrderItem struct {
	ID        int     `db:"id"         json:"id"`
	OrderID   string  `db:"order_id"   json:"order_id"`
	ProductID string  `db:"product_id" json:"product_id"`
	Quantity  int     `db:"quantity"   json:"quantity"`
	UnitPrice float64 `db:"unit_price" json:"unit_price"`
}

type UpdateOrderStatusRequest struct {
	Status OrderStatus `json:"status" validate:"required,oneof=confirmed shipped delivered cancelled"`
}

// ── Common ────────────────────────────────────────────────────────────────────

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   Role   `json:"role"`
}

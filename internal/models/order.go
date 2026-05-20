package models

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	ID          int            `json:"id" gorm:"primaryKey"`
	UserID      int            `json:"user_id" gorm:"not null"`
	TotalAmount float64        `json:"total_amount" gorm:"not null"`
	Status      string         `json:"status" gorm:"not null"`
	CreatedAt   time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	/// Relations
	User  User        `json:"-"`
	Items []OrderItem `json:"-"`
}

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

type OrderItem struct {
	ID        int            `json:"id" gorm:"primaryKey"`
	OrderID   int            `json:"order_id" gorm:"not null"`
	ProductID int            `json:"product_id" gorm:"not null"`
	Quantity  int            `json:"quantity" gorm:"not null"`
	Price     float64        `json:"price" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	/// Relations
	Order   Order   `json:"-"`
	Product Product `json:"-"`
}

type Cart struct {
	ID        int            `json:"id" gorm:"primaryKey"`
	UserID    int            `json:"user_id" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	/// Relations
	CartItems []CartItem `json:"-"`
}

type CartItem struct {
	ID        int            `json:"id" gorm:"primaryKey"`
	CartID    int            `json:"cart_id" gorm:"not null"`
	ProductID int            `json:"product_id" gorm:"not null"`
	Quantity  int            `json:"quantity" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	/// Relations
	Cart    Cart    `json:"-"`
	Product Product `json:"-"`
}

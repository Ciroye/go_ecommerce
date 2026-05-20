package dto

type AddToCartRequest struct {
	ProductID int `json:"product_id" binding:"required"`
	Quantity  int `json:"quantity" binding:"required"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" binding:"required"`
}

type CartResponse struct {
	ID          int                `json:"id"`
	UserID      int                `json:"user_id"`
	Items       []CartItemResponse `json:"items"`
	TotalAmount float64            `json:"total_amount"`
}

type CartItemResponse struct {
	ID       int             `json:"id"`
	Product  ProductResponse `json:"product"`
	Quantity int             `json:"quantity"`
	Subtotal float64         `json:"subtotal"`
}

type OrderResponse struct {
	ID          int                 `json:"id"`
	UserID      int                 `json:"user_id"`
	OrderItems  []OrderItemResponse `json:"order_items"`
	TotalAmount float64             `json:"total_amount"`
	Status      string              `json:"status"`
}

type OrderItemResponse struct {
	ID       int             `json:"id"`
	Product  ProductResponse `json:"product"`
	Quantity int             `json:"quantity"`
	Price    float64         `json:"price"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

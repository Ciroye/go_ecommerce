package services

import (
	"errors"
	"math"

	"ecommerce/internal/dto"
	"ecommerce/internal/models"
	"ecommerce/internal/utils"

	"gorm.io/gorm"
)

var (
	ErrEmptyCart            = errors.New("cart is empty")
	ErrProductInactive      = errors.New("product is not available")
	ErrInvalidOrderStatus   = errors.New("invalid order status")
)

type OrderService struct {
	db *gorm.DB
}

func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{db: db}
}

func (s *OrderService) CreateOrderFromCart(userID int) (*dto.OrderResponse, error) {
	var orderID int
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var cart models.Cart
		if err := tx.Preload("CartItems").Where("user_id = ?", userID).First(&cart).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrEmptyCart
			}
			return err
		}
		if len(cart.CartItems) == 0 {
			return ErrEmptyCart
		}

		type line struct {
			product models.Product
			qty     int
		}
		lines := make([]line, 0, len(cart.CartItems))
		var total float64

		for _, ci := range cart.CartItems {
			var p models.Product
			if err := tx.First(&p, ci.ProductID).Error; err != nil {
				return err
			}
			if !p.IsActive {
				return ErrProductInactive
			}
			if p.Stock < ci.Quantity {
				return ErrProductOutOfStock
			}
			total += p.Price * float64(ci.Quantity)
			lines = append(lines, line{product: p, qty: ci.Quantity})
		}

		order := models.Order{
			UserID:      userID,
			TotalAmount: total,
			Status:      string(models.OrderStatusPending),
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		orderID = order.ID

		for _, ln := range lines {
			oi := models.OrderItem{
				OrderID:   order.ID,
				ProductID: ln.product.ID,
				Quantity:  ln.qty,
				Price:     ln.product.Price,
			}
			if err := tx.Create(&oi).Error; err != nil {
				return err
			}
			res := tx.Model(&models.Product{}).
				Where("id = ? AND stock >= ?", ln.product.ID, ln.qty).
				Update("stock", gorm.Expr("stock - ?", ln.qty))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return ErrProductOutOfStock
			}
		}

		if err := tx.Unscoped().Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Delete(&cart).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.buildOrderResponse(orderID)
}

func (s *OrderService) GetOrder(userID, orderID int) (*dto.OrderResponse, error) {
	var order models.Order
	if err := s.db.Where("id = ? AND user_id = ?", orderID, userID).
		Preload("Items.Product.Category").
		Preload("Items.Product.Images").
		First(&order).Error; err != nil {
		return nil, err
	}
	resp := s.orderToDTO(&order)
	return &resp, nil
}

func (s *OrderService) ListOrders(userID, page, limit int) ([]dto.OrderResponse, *utils.PaginationMeta, error) {
	offset := (page - 1) * limit
	var total int64
	if err := s.db.Model(&models.Order{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	var orders []models.Order
	if err := s.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Preload("Items.Product.Category").
		Preload("Items.Product.Images").
		Find(&orders).Error; err != nil {
		return nil, nil, err
	}
	out := make([]dto.OrderResponse, len(orders))
	for i := range orders {
		out[i] = s.orderToDTO(&orders[i])
	}
	meta := utils.PaginationMeta{
		CurrentPage: page,
		PageSize:    limit,
		TotalItems:  int(total),
		TotalPages:  int(math.Ceil(float64(total) / float64(limit))),
	}
	return out, &meta, nil
}

func (s *OrderService) UpdateOrderStatus(orderID int, status string) (*dto.OrderResponse, error) {
	if !validOrderStatus(status) {
		return nil, ErrInvalidOrderStatus
	}
	var order models.Order
	if err := s.db.First(&order, orderID).Error; err != nil {
		return nil, err
	}
	order.Status = status
	if err := s.db.Save(&order).Error; err != nil {
		return nil, err
	}
	return s.buildOrderResponse(order.ID)
}

func (s *OrderService) buildOrderResponse(orderID int) (*dto.OrderResponse, error) {
	var order models.Order
	if err := s.db.Preload("Items.Product.Category").
		Preload("Items.Product.Images").
		First(&order, orderID).Error; err != nil {
		return nil, err
	}
	resp := s.orderToDTO(&order)
	return &resp, nil
}

func (s *OrderService) orderToDTO(order *models.Order) dto.OrderResponse {
	items := make([]dto.OrderItemResponse, len(order.Items))
	for i := range order.Items {
		items[i] = dto.OrderItemResponse{
			ID:       order.Items[i].ID,
			Product:  s.productToDTO(&order.Items[i].Product),
			Quantity: order.Items[i].Quantity,
			Price:    order.Items[i].Price,
		}
	}
	return dto.OrderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		OrderItems:  items,
		TotalAmount: order.TotalAmount,
		Status:      order.Status,
	}
}

func (s *OrderService) productToDTO(p *models.Product) dto.ProductResponse {
	images := make([]dto.ProductImageResponse, len(p.Images))
	for i := range p.Images {
		images[i] = dto.ProductImageResponse{
			ID:        p.Images[i].ID,
			URL:       p.Images[i].URL,
			AltText:   p.Images[i].AltText,
			IsPrimary: p.Images[i].IsPrimary,
		}
	}
	return dto.ProductResponse{
		ID:          p.ID,
		CategoryID:  p.CategoryID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		SKU:         p.SKU,
		IsActive:    p.IsActive,
		Category: dto.CategoryResponse{
			ID:          p.Category.ID,
			Name:        p.Category.Name,
			Description: p.Category.Description,
			IsActive:    p.Category.IsActive,
		},
		Images: images,
	}
}

func validOrderStatus(status string) bool {
	switch models.OrderStatus(status) {
	case models.OrderStatusPending,
		models.OrderStatusProcessing,
		models.OrderStatusShipped,
		models.OrderStatusDelivered,
		models.OrderStatusCancelled:
		return true
	default:
		return false
	}
}

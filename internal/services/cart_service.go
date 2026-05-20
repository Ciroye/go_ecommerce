package services

import (
	"ecommerce/internal/dto"
	"ecommerce/internal/models"

	"errors"

	"gorm.io/gorm"
)

var ErrProductOutOfStock = errors.New("product out of stock")

type CartService struct {
	db *gorm.DB
}

func NewCartService(db *gorm.DB) *CartService {
	return &CartService{db: db}
}

func (s *CartService) GetCart(userID int) (*dto.CartResponse, error) {
	var cart models.Cart
	if err := s.db.Preload("CartItems.Product.Category").Where("user_id = ?", userID).First(&cart).Error; err != nil {
		return nil, err
	}
	return s.convertCartToResponse(&cart), nil
}

func (s *CartService) AddToCart(userID int, req *dto.AddToCartRequest) (*dto.CartResponse, error) {
	var product models.Product
	if err := s.db.First(&product, req.ProductID).Error; err != nil {
		return nil, err
	}
	if product.Stock < req.Quantity {
		return nil, ErrProductOutOfStock
	}
	var cart models.Cart
	if err := s.db.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		cart = models.Cart{
			UserID: userID,
		}
		if err := s.db.Create(&cart).Error; err != nil {
			return nil, err
		}
	}
	var cartItem models.CartItem
	if err := s.db.Where("cart_id = ? AND product_id = ?", cart.ID, product.ID).First(&cartItem).Error; err != nil {
		cartItem = models.CartItem{
			CartID:    cart.ID,
			ProductID: product.ID,
			Quantity:  req.Quantity,
		}
		if err := s.db.Create(&cartItem).Error; err != nil {
			return nil, err
		}
	} else {
		cartItem.Quantity += req.Quantity
		if err := s.db.Save(&cartItem).Error; err != nil {
			return nil, err
		}
	}
	return s.GetCart(userID)
}

func (s *CartService) UpdateCartItem(userID int, itemID int, req *dto.UpdateCartItemRequest) (*dto.CartResponse, error) {
	var cartItem models.CartItem
	if err := s.db.Joins("JOIN carts ON cart_items.cart_id = carts.id").
		Where("cart_items.id = ? AND carts.user_id = ?", itemID, userID).
		First(&cartItem).Error; err != nil {
		return nil, err
	}
	var product models.Product
	if err := s.db.First(&product, cartItem.ProductID).Error; err != nil {
		return nil, err
	}
	if product.Stock < req.Quantity {
		return nil, ErrProductOutOfStock
	}
	cartItem.Quantity = req.Quantity
	if err := s.db.Save(&cartItem).Error; err != nil {
		return nil, err
	}
	return s.GetCart(userID)
}

func (s *CartService) convertCartToResponse(cart *models.Cart) *dto.CartResponse {
	cartItems := make([]dto.CartItemResponse, len(cart.CartItems))
	var totalAmount float64
	for i := range cart.CartItems {
		subtotal := float64(cart.CartItems[i].Quantity) * cart.CartItems[i].Product.Price
		totalAmount += subtotal
		cartItems[i] = dto.CartItemResponse{
			ID: cart.CartItems[i].ID,
			Product: dto.ProductResponse{
				ID:          cart.CartItems[i].Product.ID,
				CategoryID:  cart.CartItems[i].Product.CategoryID,
				Name:        cart.CartItems[i].Product.Name,
				Description: cart.CartItems[i].Product.Description,
				Price:       cart.CartItems[i].Product.Price,
				Stock:       cart.CartItems[i].Product.Stock,
				SKU:         cart.CartItems[i].Product.SKU,
				IsActive:    cart.CartItems[i].Product.IsActive,
				Category: dto.CategoryResponse{
					ID:          cart.CartItems[i].Product.Category.ID,
					Name:        cart.CartItems[i].Product.Category.Name,
					Description: cart.CartItems[i].Product.Category.Description,
					IsActive:    cart.CartItems[i].Product.Category.IsActive,
				},
			},
			Quantity: cart.CartItems[i].Quantity,
			Subtotal: subtotal,
		}
	}
	return &dto.CartResponse{
		ID:          cart.ID,
		UserID:      cart.UserID,
		Items:       cartItems,
		TotalAmount: totalAmount,
	}
}

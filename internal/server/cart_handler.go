package server

import (
	"errors"
	"net/http"

	"ecommerce/internal/dto"
	"ecommerce/internal/services"
	"ecommerce/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// getCart godoc
// @Summary Get shopping cart
// @Tags Cart
// @Produce json
// @Security BearerAuth
// @Success 200 {object} envelopeCartDoc
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 404 {object} errResponseDoc "Cart not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/cart [get]
func (s *Server) getCart(c *gin.Context) {
	userID := c.GetInt("user_id")

	cart, err := s.cartService.GetCart(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Cart not found", err)
			return
		}
		s.logger.Error().Err(err).Msg("cart request failed")
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.SuccessResponse(c, "Cart fetched successfully", cart)
}

// addToCart godoc
// @Summary Add item to cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.AddToCartRequest true "Product and quantity"
// @Success 200 {object} envelopeCartDoc
// @Failure 400 {object} errResponseDoc "Validation or insufficient stock"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 404 {object} errResponseDoc "Product not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/cart/items [post]
func (s *Server) addToCart(c *gin.Context) {
	var req dto.AddToCartRequest
	if !s.bindJSON(c, &req) {
		return
	}
	userID := c.GetInt("user_id")

	cart, err := s.cartService.AddToCart(userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Product not found", err)
		case errors.Is(err, services.ErrProductOutOfStock):
			utils.BadRequestResponse(c, err.Error(), err)
		default:
			s.logger.Error().Err(err).Msg("cart request failed")
			utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		}
		return
	}
	utils.SuccessResponse(c, "Cart updated successfully", cart)
}

// updateCartItem godoc
// @Summary Update cart line quantity
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Cart line item ID"
// @Param body body dto.UpdateCartItemRequest true "New quantity"
// @Success 200 {object} envelopeCartDoc
// @Failure 400 {object} errResponseDoc "Invalid id, body, or insufficient stock"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 404 {object} errResponseDoc "Cart item not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/cart/items/{id} [put]
func (s *Server) updateCartItem(c *gin.Context) {
	itemID, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateCartItemRequest
	if !s.bindJSON(c, &req) {
		return
	}
	userID := c.GetInt("user_id")

	cart, err := s.cartService.UpdateCartItem(userID, itemID, &req)
	if err != nil {
		s.respondCartError(c, err)
		return
	}
	utils.SuccessResponse(c, "Cart updated successfully", cart)
}

func (s *Server) respondCartError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		utils.ErrorResponse(c, http.StatusNotFound, "Cart item not found", err)
	case errors.Is(err, services.ErrProductOutOfStock):
		utils.BadRequestResponse(c, err.Error(), err)
	default:
		s.logger.Error().Err(err).Msg("cart request failed")
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
	}
}

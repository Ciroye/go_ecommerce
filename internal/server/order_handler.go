package server

import (
	"errors"
	"net/http"
	"strconv"

	"ecommerce/internal/dto"
	"ecommerce/internal/services"
	"ecommerce/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// createOrder godoc
// @Summary Place order from cart
// @Description Creates an order from the authenticated user's current cart (no JSON body).
// @Tags Orders
// @Produce json
// @Security BearerAuth
// @Success 201 {object} envelopeOrderDoc
// @Failure 400 {object} errResponseDoc "Empty cart, inactive product, or stock issue"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/orders [post]
func (s *Server) createOrder(c *gin.Context) {
	userID := c.GetInt("user_id")

	order, err := s.orderService.CreateOrderFromCart(userID)
	if err != nil {
		s.respondOrderError(c, err)
		return
	}
	utils.CreatedResponse(c, "Order placed successfully", order)
}

// listOrders godoc
// @Summary List my orders
// @Tags Orders
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page (1-based)" default(1) minimum(1)
// @Param limit query int false "Page size" default(10) minimum(1)
// @Success 200 {object} envelopeOrdersPageDoc
// @Failure 400 {object} errResponseDoc "Invalid pagination"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/orders [get]
func (s *Server) listOrders(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		utils.BadRequestResponse(c, "Invalid page", err)
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		utils.BadRequestResponse(c, "Invalid limit", err)
		return
	}
	userID := c.GetInt("user_id")

	orders, meta, err := s.orderService.ListOrders(userID, page, limit)
	if err != nil {
		s.logger.Error().Err(err).Msg("list orders failed")
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.PaginatedSuccessResponse(c, "Orders fetched successfully", orders, *meta)
}

// getOrder godoc
// @Summary Get order by ID
// @Description Returns the order if it belongs to the authenticated user.
// @Tags Orders
// @Produce json
// @Security BearerAuth
// @Param id path int true "Order ID"
// @Success 200 {object} envelopeOrderDoc
// @Failure 400 {object} errResponseDoc "Invalid id"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 404 {object} errResponseDoc "Order not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/orders/{id} [get]
func (s *Server) getOrder(c *gin.Context) {
	id, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}
	userID := c.GetInt("user_id")

	order, err := s.orderService.GetOrder(userID, id)
	if err != nil {
		s.respondOrderError(c, err)
		return
	}
	utils.SuccessResponse(c, "Order fetched successfully", order)
}

// updateOrderStatus godoc
// @Summary Update order status
// @Description Admin only. Updates fulfillment status (e.g. pending, shipped).
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Order ID"
// @Param body body dto.UpdateOrderStatusRequest true "New status"
// @Success 200 {object} envelopeOrderDoc
// @Failure 400 {object} errResponseDoc "Invalid id, body, or status transition"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 403 {object} errResponseDoc "Forbidden (non-admin)"
// @Failure 404 {object} errResponseDoc "Order not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/orders/{id}/status [put]
func (s *Server) updateOrderStatus(c *gin.Context) {
	id, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateOrderStatusRequest
	if !s.bindJSON(c, &req) {
		return
	}

	order, err := s.orderService.UpdateOrderStatus(id, req.Status)
	if err != nil {
		s.respondOrderError(c, err)
		return
	}
	utils.SuccessResponse(c, "Order status updated successfully", order)
}

func (s *Server) respondOrderError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", err)
	case errors.Is(err, services.ErrEmptyCart):
		utils.BadRequestResponse(c, err.Error(), err)
	case errors.Is(err, services.ErrProductInactive):
		utils.BadRequestResponse(c, err.Error(), err)
	case errors.Is(err, services.ErrProductOutOfStock):
		utils.BadRequestResponse(c, err.Error(), err)
	case errors.Is(err, services.ErrInvalidOrderStatus):
		utils.BadRequestResponse(c, err.Error(), err)
	default:
		s.logger.Error().Err(err).Msg("order request failed")
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
	}
}

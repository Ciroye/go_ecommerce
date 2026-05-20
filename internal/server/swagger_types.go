package server

import (
	"ecommerce/internal/dto"
	"ecommerce/internal/utils"
)

// The types in this file exist only for swag/OpenAPI generation.
// They mirror the JSON shapes produced by internal/utils response helpers.

// errResponseDoc documents failed responses (4xx/5xx) using utils.ErrorResponse.
type errResponseDoc struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Error   string `json:"error"`
}

type healthResponseDoc struct {
	Status string `json:"status" example:"ok"`
}

type envelopeAuthDoc struct {
	Success bool              `json:"success" example:"true"`
	Message string            `json:"message"`
	Data    dto.AuthResponse  `json:"data"`
	Error   string            `json:"error" example:""`
}

type envelopeUserDoc struct {
	Success bool             `json:"success" example:"true"`
	Message string           `json:"message"`
	Data    dto.UserResponse `json:"data"`
	Error   string           `json:"error" example:""`
}

type envelopeProductDoc struct {
	Success bool                `json:"success" example:"true"`
	Message string              `json:"message"`
	Data    dto.ProductResponse `json:"data"`
	Error   string              `json:"error" example:""`
}

type envelopeProductsPageDoc struct {
	Success bool                    `json:"success" example:"true"`
	Message string                  `json:"message"`
	Data    []dto.ProductResponse   `json:"data"`
	Meta    utils.PaginationMeta    `json:"meta"`
	Error   string                  `json:"error" example:""`
}

type envelopeCategoriesDoc struct {
	Success bool                    `json:"success" example:"true"`
	Message string                  `json:"message"`
	Data    []dto.CategoryResponse  `json:"data"`
	Error   string                  `json:"error" example:""`
}

type envelopeCategoryDoc struct {
	Success bool                 `json:"success" example:"true"`
	Message string               `json:"message"`
	Data    dto.CategoryResponse `json:"data"`
	Error   string               `json:"error" example:""`
}

type envelopeCartDoc struct {
	Success bool             `json:"success" example:"true"`
	Message string           `json:"message"`
	Data    dto.CartResponse `json:"data"`
	Error   string           `json:"error" example:""`
}

type envelopeOrderDoc struct {
	Success bool              `json:"success" example:"true"`
	Message string            `json:"message"`
	Data    dto.OrderResponse `json:"data"`
	Error   string            `json:"error" example:""`
}

type envelopeOrdersPageDoc struct {
	Success bool                  `json:"success" example:"true"`
	Message string                `json:"message"`
	Data    []dto.OrderResponse   `json:"data"`
	Meta    utils.PaginationMeta  `json:"meta"`
	Error   string                `json:"error" example:""`
}

type envelopeStringDataDoc struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message"`
	Data    string `json:"data" example:"https://example.com/image.jpg"`
	Error   string `json:"error" example:""`
}

type envelopeEmptyDataDoc struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Error   string `json:"error" example:""`
}

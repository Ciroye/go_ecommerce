package server

import (
	"errors"
	"net/http"
	"strconv"

	"ecommerce/internal/dto"
	"ecommerce/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// listProducts godoc
// @Summary List products
// @Description Returns a paginated list of active products.
// @Tags Products
// @Produce json
// @Param page query int false "Page (1-based)" default(1) minimum(1)
// @Param limit query int false "Page size" default(10) minimum(1)
// @Success 200 {object} envelopeProductsPageDoc
// @Failure 400 {object} errResponseDoc "Invalid pagination"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/products [get]
func (s *Server) listProducts(c *gin.Context) {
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

	products, meta, err := s.productService.GetProducts(page, limit)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.PaginatedSuccessResponse(c, "Products fetched successfully", products, *meta)
}

// getProduct godoc
// @Summary Get product by ID
// @Tags Products
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} envelopeProductDoc
// @Failure 400 {object} errResponseDoc "Invalid id"
// @Failure 404 {object} errResponseDoc "Product not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/products/{id} [get]
func (s *Server) getProduct(c *gin.Context) {
	id, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}

	product, err := s.productService.GetProduct(id)
	if err != nil {
		s.respondProductError(c, err)
		return
	}
	utils.SuccessResponse(c, "Product fetched successfully", product)
}

// createProduct godoc
// @Summary Create product
// @Description Admin only. Creates a new catalog product.
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.CreateProductRequest true "Product payload"
// @Success 201 {object} envelopeProductDoc
// @Failure 400 {object} errResponseDoc "Invalid request body"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 403 {object} errResponseDoc "Forbidden (non-admin)"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/products [post]
func (s *Server) createProduct(c *gin.Context) {
	var req dto.CreateProductRequest
	if !s.bindJSON(c, &req) {
		return
	}

	product, err := s.productService.CreateProduct(&req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.CreatedResponse(c, "Product created successfully", product)
}

// updateProduct godoc
// @Summary Update product
// @Description Admin only.
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param body body dto.UpdateProductRequest true "Product fields"
// @Success 200 {object} envelopeProductDoc
// @Failure 400 {object} errResponseDoc "Invalid id or body"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 403 {object} errResponseDoc "Forbidden (non-admin)"
// @Failure 404 {object} errResponseDoc "Product not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/products/{id} [put]
func (s *Server) updateProduct(c *gin.Context) {
	id, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateProductRequest
	if !s.bindJSON(c, &req) {
		return
	}

	product, err := s.productService.UpdateProduct(id, &req)
	if err != nil {
		s.respondProductError(c, err)
		return
	}
	utils.SuccessResponse(c, "Product updated successfully", product)
}

// deleteProduct godoc
// @Summary Delete product
// @Description Admin only (soft delete).
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} envelopeEmptyDataDoc
// @Failure 400 {object} errResponseDoc "Invalid id"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 403 {object} errResponseDoc "Forbidden (non-admin)"
// @Failure 404 {object} errResponseDoc "Product not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/products/{id} [delete]
func (s *Server) deleteProduct(c *gin.Context) {
	id, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}

	if err := s.productService.DeleteProduct(id); err != nil {
		s.respondProductError(c, err)
		return
	}
	utils.SuccessResponse(c, "Product deleted successfully", nil)
}

// getCategories godoc
// @Summary List categories
// @Tags Categories
// @Produce json
// @Success 200 {object} envelopeCategoriesDoc
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/categories [get]
func (s *Server) getCategories(c *gin.Context) {
	categories, err := s.productService.GetCategories()
	if err != nil {
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.SuccessResponse(c, "Categories fetched successfully", categories)
}

// createCategory godoc
// @Summary Create category
// @Description Admin only.
// @Tags Categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.CreateCategoryRequest true "Category payload"
// @Success 201 {object} envelopeCategoryDoc
// @Failure 400 {object} errResponseDoc "Invalid request body"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 403 {object} errResponseDoc "Forbidden (non-admin)"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/categories [post]
func (s *Server) createCategory(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if !s.bindJSON(c, &req) {
		return
	}

	category, err := s.productService.CreateCategory(&req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.CreatedResponse(c, "Category created successfully", category)
}

// updateCategory godoc
// @Summary Update category
// @Description Admin only.
// @Tags Categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Category ID"
// @Param body body dto.UpdateCategoryRequest true "Category fields"
// @Success 200 {object} envelopeCategoryDoc
// @Failure 400 {object} errResponseDoc "Invalid id or body"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 403 {object} errResponseDoc "Forbidden (non-admin)"
// @Failure 404 {object} errResponseDoc "Category not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/categories/{id} [put]
func (s *Server) updateCategory(c *gin.Context) {
	id, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateCategoryRequest
	if !s.bindJSON(c, &req) {
		return
	}

	category, err := s.productService.UpdateCategory(id, &req)
	if err != nil {
		s.respondCategoryError(c, err)
		return
	}
	utils.SuccessResponse(c, "Category updated successfully", category)
}

// deleteCategory godoc
// @Summary Delete category
// @Description Admin only.
// @Tags Categories
// @Produce json
// @Security BearerAuth
// @Param id path int true "Category ID"
// @Success 200 {object} envelopeEmptyDataDoc
// @Failure 400 {object} errResponseDoc "Invalid id"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 403 {object} errResponseDoc "Forbidden (non-admin)"
// @Failure 404 {object} errResponseDoc "Category not found"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/categories/{id} [delete]
func (s *Server) deleteCategory(c *gin.Context) {
	id, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}

	if err := s.productService.DeleteCategory(id); err != nil {
		s.respondCategoryError(c, err)
		return
	}
	utils.SuccessResponse(c, "Category deleted successfully", nil)
}

func (s *Server) parseIDParam(c *gin.Context, name string) (int, bool) {
	raw := c.Param(name)
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 {
		utils.BadRequestResponse(c, "Invalid id", err)
		return 0, false
	}
	return id, true
}

func (s *Server) respondProductError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found", err)
		return
	}
	s.logger.Error().Err(err).Msg("product request failed")
	utils.InternalServerErrorResponse(c, "Internal Server Error", err)
}

func (s *Server) respondCategoryError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		utils.ErrorResponse(c, http.StatusNotFound, "Category not found", err)
		return
	}
	s.logger.Error().Err(err).Msg("category request failed")
	utils.InternalServerErrorResponse(c, "Internal Server Error", err)
}

// uploadProductImage godoc
// @Summary Upload product image
// @Description Admin only. Multipart form with field name `image`.
// @Tags Products
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param image formData file true "Image file"
// @Success 200 {object} envelopeStringDataDoc "data is the public image URL string"
// @Failure 400 {object} errResponseDoc "Invalid id or missing file"
// @Failure 401 {object} errResponseDoc "Unauthorized"
// @Failure 403 {object} errResponseDoc "Forbidden (non-admin)"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/products/{id}/images [post]
func (s *Server) uploadProductImage(c *gin.Context) {
	productID, ok := s.parseIDParam(c, "id")
	if !ok {
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		utils.BadRequestResponse(c, "Image file is required", err)
		return
	}

	url, err := s.uploadService.UploadProductImage(file, productID)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.SuccessResponse(c, "Product image uploaded successfully", url)
}

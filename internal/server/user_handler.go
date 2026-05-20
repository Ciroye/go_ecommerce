package server

import (
	"ecommerce/internal/dto"
	"ecommerce/internal/utils"

	"github.com/gin-gonic/gin"
)

// getProfile godoc
// @Summary Get current user profile
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} envelopeUserDoc
// @Failure 401 {object} errResponseDoc "Missing or invalid bearer token"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/users/profile [get]
func (s *Server) getProfile(c *gin.Context) {
	userID := c.GetInt("user_id")

	profile, err := s.userService.GetProfile(userID)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.SuccessResponse(c, "Profile fetched successfully", profile)
}

// updateProfile godoc
// @Summary Update current user profile
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.UpdateProfileRequest true "Profile fields"
// @Success 200 {object} envelopeUserDoc
// @Failure 400 {object} errResponseDoc "Invalid request body"
// @Failure 401 {object} errResponseDoc "Missing or invalid bearer token"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/users/profile [put]
func (s *Server) updateProfile(c *gin.Context) {
	var req dto.UpdateProfileRequest
	if !s.bindJSON(c, &req) {
		return
	}
	userID := c.GetInt("user_id")

	profile, err := s.userService.UpdateProfile(userID, &req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Internal Server Error", err)
		return
	}
	utils.SuccessResponse(c, "Profile updated successfully", profile)
}

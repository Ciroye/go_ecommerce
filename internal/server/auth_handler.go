package server

import (
	"errors"

	"ecommerce/internal/dto"
	"ecommerce/internal/services"
	"ecommerce/internal/utils"

	"github.com/gin-gonic/gin"
)

// register godoc
// @Summary Register a new account
// @Description Creates a user and returns JWT access and refresh tokens.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.RegisterRequest true "Registration payload"
// @Success 201 {object} envelopeAuthDoc
// @Failure 400 {object} errResponseDoc "Invalid request body"
// @Failure 409 {object} errResponseDoc "Email already registered"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/auth/register [post]
func (s *Server) register(c *gin.Context) {
	var req dto.RegisterRequest
	if !s.bindJSON(c, &req) {
		return
	}
	authResponse, err := s.authService.Register(&req)
	if err != nil {
		s.respondAuthError(c, err)
		return
	}
	utils.CreatedResponse(c, "User created successfully", authResponse)
}

// login godoc
// @Summary Login
// @Description Returns JWT access and refresh tokens for valid credentials.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.LoginRequest true "Credentials"
// @Success 200 {object} envelopeAuthDoc
// @Failure 400 {object} errResponseDoc "Invalid request body"
// @Failure 401 {object} errResponseDoc "Invalid email or password"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/auth/login [post]
func (s *Server) login(c *gin.Context) {
	var req dto.LoginRequest
	if !s.bindJSON(c, &req) {
		return
	}
	authResponse, err := s.authService.Login(&req)
	if err != nil {
		s.respondAuthError(c, err)
		return
	}
	utils.SuccessResponse(c, "Login successful", authResponse)
}

// refreshToken godoc
// @Summary Refresh access token
// @Description Issues a new access token (and refresh token) using a valid refresh token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} envelopeAuthDoc
// @Failure 400 {object} errResponseDoc "Invalid request body"
// @Failure 401 {object} errResponseDoc "Invalid or expired refresh token"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/auth/refresh-token [post]
func (s *Server) refreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if !s.bindJSON(c, &req) {
		return
	}
	authResponse, err := s.authService.RefreshToken(&req)
	if err != nil {
		s.respondAuthError(c, err)
		return
	}
	utils.SuccessResponse(c, "Token refreshed successfully", authResponse)
}

// logout godoc
// @Summary Logout
// @Description Invalidates the given refresh token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.RefreshTokenRequest true "Refresh token to revoke"
// @Success 200 {object} envelopeEmptyDataDoc
// @Failure 400 {object} errResponseDoc "Invalid request body"
// @Failure 401 {object} errResponseDoc "Invalid or expired refresh token"
// @Failure 500 {object} errResponseDoc "Internal error"
// @Router /api/v1/auth/logout [post]
func (s *Server) logout(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if !s.bindJSON(c, &req) {
		return
	}
	if err := s.authService.Logout(req.RefreshToken); err != nil {
		s.respondAuthError(c, err)
		return
	}
	utils.SuccessResponse(c, "Logged out successfully", nil)
}

// bindJSON decodes the body; on failure it writes 400 and returns false.
func (s *Server) bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err)
		return false
	}
	return true
}

func (s *Server) respondAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrEmailTaken):
		utils.ConflictResponse(c, "Email already registered", err)
	case errors.Is(err, services.ErrInvalidCredentials):
		utils.UnauthorizedResponse(c, "Invalid email or password", nil)
	case errors.Is(err, services.ErrInvalidRefreshToken):
		utils.UnauthorizedResponse(c, "Invalid or expired refresh token", nil)
	default:
		s.logger.Error().Err(err).Msg("auth request failed")
		utils.InternalServerErrorResponse(c, "Something went wrong", nil)
	}
}

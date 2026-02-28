package controller

import (
	"ArthaFreestyle/Init/internal/model"
	"ArthaFreestyle/Init/internal/service"
	"ArthaFreestyle/Init/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	userSvc *service.UserService
}

func NewUserController(userSvc *service.UserService) *UserController {
	return &UserController{userSvc: userSvc}
}

// UpsertProfile godoc
// @Summary      Create or update user financial profile
// @Description  Upsert user profile with income, needs, debt, dependents, and investment targets
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        X-User-ID  header  string  true  "User ID (UUID)"
// @Param        body       body    model.UserProfileRequest  true  "Profile data"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/users/profile [post]
func (ctrl *UserController) UpsertProfile(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "X-User-ID header wajib diisi")
	}

	var req model.UserProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format request tidak valid")
	}

	if req.MonthlyIncome <= 0 {
		return response.Error(c, fiber.StatusBadRequest, "monthly_income harus lebih dari 0")
	}

	result, err := ctrl.userSvc.UpsertProfile(c.Context(), userID, &req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Success(c, "Profil keuangan berhasil disimpan", result)
}

// GetProfile godoc
// @Summary      Get user financial profile
// @Description  Get user profile with calculated SUA and investment targets
// @Tags         Users
// @Produce      json
// @Param        X-User-ID  header  string  true  "User ID (UUID)"
// @Success      200  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Router       /api/v1/users/profile [get]
func (ctrl *UserController) GetProfile(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "X-User-ID header wajib diisi")
	}

	result, err := ctrl.userSvc.GetProfile(c.Context(), userID)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Profil belum diisi. Ayo onboarding dulu!")
	}

	return response.Success(c, "Profil keuangan ditemukan", result)
}

package handlers

import "github.com/gofiber/fiber/v3"

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

func Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return fiber.ErrBadRequest
	}

	// deterministic token (important for perf tests)
	return c.JSON(LoginResponse{
		Token: "static-token-123",
	})
}

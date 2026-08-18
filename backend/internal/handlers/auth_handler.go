package handlers

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/saputra-rajut/backend/internal/config"
	"golang.org/x/crypto/bcrypt"
)

// AdminLogin handles admin staff authentication and issues signed JWT tokens.
func (a *API) AdminLogin(c *fiber.Ctx) error {
	var req struct {
		Email      string `json:"email"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		RememberMe bool   `json:"rememberMe"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format permintaan tidak valid."})
	}

	identifier := strings.TrimSpace(req.Email)
	if identifier == "" {
		identifier = strings.TrimSpace(req.Username)
	}
	if identifier == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Email atau username staf wajib diisi."})
	}

	admin, err := a.Store.GetAdminByEmail(identifier)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Email atau kata sandi tidak valid.",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Email atau kata sandi tidak valid.",
		})
	}

	// Generate JWT Token
	cfg := config.Load()
	secret := []byte(cfg.JWTSecret)
	if len(secret) == 0 {
		secret = []byte("saputra-rajut-dev-secret-change-me")
	}

	ttl := 24 * time.Hour
	if req.RememberMe {
		ttl = 30 * 24 * time.Hour
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   admin.ID,
		"email": admin.Email,
		"name":  admin.Name,
		"role":  admin.Role,
		"exp":   time.Now().Add(ttl).Unix(),
	})

	tokenString, err := token.SignedString(secret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal menerbitkan sesi token."})
	}

	return c.JSON(fiber.Map{
		"token": tokenString,
		"email": admin.Email,
		"name":  admin.Name,
		"role":  admin.Role,
	})
}

// AdminMe returns the current authenticated staff identity extracted from the JWT token.
func (a *API) AdminMe(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthenticated"})
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	cfg := config.Load()
	secret := []byte(cfg.JWTSecret)
	if len(secret) == 0 {
		secret = []byte("saputra-rajut-dev-secret-change-me")
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Sesi kedaluwarsa atau token tidak valid."})
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid claims"})
	}

	return c.JSON(fiber.Map{
		"id":    claims["sub"],
		"email": claims["email"],
		"name":  claims["name"],
		"role":  claims["role"],
	})
}

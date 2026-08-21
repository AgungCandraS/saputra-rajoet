package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/saputra-rajut/backend/internal/config"
)

var allowedImageExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".svg":  true,
	".ico":  true,
}

var allowedImageMimeTypes = map[string]bool{
	"image/jpeg":                 true,
	"image/png":                  true,
	"image/webp":                 true,
	"image/svg+xml":              true,
	"image/x-icon":               true,
	"image/vnd.microsoft.icon":   true,
	"application/octet-stream":   false,
}

// UploadFile handles multipart image uploads for products, logos, and banners.
func (a *API) UploadFile(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		file, err = c.FormFile("image")
	}
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "File gambar tidak ditemukan dalam permintaan form-data.",
		})
	}

	// 1. Validate File Size (Max 10MB)
	const maxFileSize = 10 * 1024 * 1024
	if file.Size > maxFileSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Ukuran file terlalu besar. Maksimum ukuran file adalah 10 MB.",
		})
	}

	// 2. Validate Extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedImageExtensions[ext] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fmt.Sprintf("Format file tidak didukung: %s. Gunakan JPG, PNG, WebP, SVG, atau ICO.", ext),
		})
	}

	// 3. Validate Header MIME Type
	mime := strings.ToLower(file.Header.Get("Content-Type"))
	if mime != "" && !allowedImageMimeTypes[mime] && !strings.HasPrefix(mime, "image/") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Tipe file bukan merupakan gambar yang valid.",
		})
	}

	// 4. Ensure uploads directory exists
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mempersiapkan direktori penyimpanan file di server.",
		})
	}

	// 5. Generate secure random filename
	safeFilename := fmt.Sprintf("sr_%d_%s%s", time.Now().Unix(), uuid.NewString()[:8], ext)
	dstPath := filepath.Join(uploadDir, safeFilename)

	if err := c.SaveFile(file, dstPath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal menyimpan file ke server: " + err.Error(),
		})
	}

	// Best-effort mirror copy to frontend public directory if present for dev instant static serving
	frontendUploadDir := filepath.Join("..", "frontend", "public", "uploads")
	if st, err := os.Stat(filepath.Join("..", "frontend", "public")); err == nil && st.IsDir() {
		_ = os.MkdirAll(frontendUploadDir, 0755)
		_ = copyLocalFile(dstPath, filepath.Join(frontendUploadDir, safeFilename))
	}

	cfg := config.Load()
	backendHost := "http://localhost:" + cfg.Port
	fullURL := fmt.Sprintf("%s/uploads/%s", backendHost, safeFilename)

	return c.JSON(fiber.Map{
		"success":  true,
		"url":      fullURL,
		"path":     fmt.Sprintf("/uploads/%s", safeFilename),
		"filename": safeFilename,
		"size":     file.Size,
		"mime":     mime,
	})
}

func copyLocalFile(src, dst string) error {
	in, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, in, 0644)
}

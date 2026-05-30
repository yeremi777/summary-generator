package main

import (
	"encoding/base64"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"summary-generator/renderer"
	"summary-generator/types"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 10 * time.Minute,
	})

	app.Use(cors.New())
	app.Static("/", "./public")

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello World!")
	})

	app.Post("/generate", func(c *fiber.Ctx) error {
		var req types.GenerateRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(types.ErrorResponse{Success: false, Message: "Invalid request body"})
		}

		if req.Text == "" {
			return c.Status(400).JSON(types.ErrorResponse{Success: false, Message: "Text field is required"})
		}

		if req.Format == "" {
			return c.Status(400).JSON(types.ErrorResponse{Success: false, Message: "Format field is required"})
		}

		generatedURL, err := renderer.Generate(req.Text, req.Filename, req.Format)
		if errors.Is(err, renderer.ErrUnsupportedFormat) {
			return c.Status(400).JSON(types.ErrorResponse{Success: false, Message: "Format must be pdf or md"})
		}
		if err != nil {
			return c.Status(500).JSON(types.ErrorResponse{Success: false, Error: err.Error()})
		}

		return c.Status(200).JSON(types.SuccessResponse{Success: true, Message: "Data generated successfully", Data: generatedURL})
	})

	app.Get("/download/:value", func(c *fiber.Ctx) error {
		filenameParam := c.Query("filename")

		decoded, err := base64.StdEncoding.DecodeString(c.Params("value"))
		if err != nil {
			return c.Status(400).JSON(types.ErrorResponse{Success: false, Error: "Invalid file reference"})
		}
		decodedStr := string(decoded)

		var downloadName string
		if filenameParam != "" {
			name, err := url.QueryUnescape(filenameParam)
			if err != nil {
				name = filenameParam
			}
			// replace "/" to prevent path traversal in the download filename
			downloadName = strings.ReplaceAll(name, "/", "／")
		} else {
			downloadName = strings.ReplaceAll(decodedStr, "/", "／")
		}

		filePath := filepath.Join(".", "public", "uploads", decodedStr)
		if err := c.Download(filePath, downloadName); err != nil {
			return c.Status(500).JSON(types.ErrorResponse{Success: false, Error: err.Error()})
		}
		return nil
	})

	app.Listen(":" + port)
}

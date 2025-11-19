package main

import (
	"fmt"
	"log"

	"sender/limiters"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

const receiverURL = "http://localhost:3000/receive"

func main() {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
	})

	app.Use(cors.New())

	// 基本庫 limiter 端點
	app.Get("/test/basic", func(c *fiber.Ctx) error {
		fmt.Println("\n🧪 開始測試: 基本庫 Limiter (golang.org/x/time/rate)")
		result := limiters.TestBasicLimiter(receiverURL)
		return c.JSON(result)
	})

	// Juju ratelimit 端點
	app.Get("/test/juju", func(c *fiber.Ctx) error {
		fmt.Println("\n🧪 開始測試: Juju Ratelimit (github.com/juju/ratelimit)")
		result := limiters.TestJujuLimiter(receiverURL)
		return c.JSON(result)
	})

	// Uber ratelimit 端點
	app.Get("/test/uber", func(c *fiber.Ctx) error {
		fmt.Println("\n🧪 開始測試: Uber Ratelimit (go.uber.org/ratelimit)")
		result := limiters.TestUberLimiter(receiverURL)
		return c.JSON(result)
	})

	fmt.Println("🚀 發送端伺服器啟動於 http://localhost:4000")
	fmt.Println("📝 可用端點:")
	fmt.Println("   - GET /test/basic  (基本庫 Limiter)")
	fmt.Println("   - GET /test/juju   (Juju Ratelimit)")
	fmt.Println("   - GET /test/uber   (Uber Ratelimit)")
	log.Fatal(app.Listen(":4000"))
}


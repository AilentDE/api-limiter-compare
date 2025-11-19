package main

import (
	"fmt"
	"log"

	"receiver/stats"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// 建立統計追蹤器
	tracker := stats.NewTracker()

	// 建立 Fiber 應用
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
	})

	// 啟用 CORS
	app.Use(cors.New())

	// 接收端點
	app.Get("/receive", func(c *fiber.Ctx) error {
		tracker.RecordRequest()
		return c.SendString("OK")
	})

	// 啟動伺服器
	fmt.Println("🚀 接收端伺服器啟動於 http://localhost:3000")
	fmt.Println("📊 等待接收請求...")
	log.Fatal(app.Listen(":3000"))
}


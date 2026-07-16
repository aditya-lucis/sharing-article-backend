package main

import (
	"log"
	"os"

	"sharing-vision-backend/config"
	"sharing-vision-backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Inisialisasi Database
	config.ConnectDatabase()

	// 2. Setup Gin Router
	r := gin.Default()

	// 3. Pasang CORS Middleware agar Vue (Frontend) bisa hit API ini
	r.Use(cors.Default())

	// 4. Daftarkan Routes
	routes.SetupRoutes(r)

	// 5. Ambil port dari .env, default ke 8080 kalau kosong
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// 6. Jalankan Server
	log.Println("Server is running on port", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

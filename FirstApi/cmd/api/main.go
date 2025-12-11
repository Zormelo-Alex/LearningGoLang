package main

import (
	"example/FirstApi/internal/config"
	"example/FirstApi/internal/database"
	"example/FirstApi/internal/router"
	"log"
)

func main() {
	cfg := config.LoadConfig()
	cfg.Print()
	database.Connect(cfg)
	r := router.SetupRouter()
	log.Println("Server running on port 3000")
	r.Run(cfg.Port)
}

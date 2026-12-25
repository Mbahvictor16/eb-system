package main

import (
	"github.com/Mbahvictor16/eb-system/db"
	"github.com/Mbahvictor16/eb-system/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run(":8080") // localhost:8080
}

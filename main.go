package main

import (
	
	"example.com/rest-api/db"
	"github.com/gin-gonic/gin"
	"example.com/rest-api/routes"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run(":8080") // localhost:8080
}


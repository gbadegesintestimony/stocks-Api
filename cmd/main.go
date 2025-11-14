package main

import (
	"stocksAPI/config"
	"stocksAPI/database"
	"stocksAPI/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()

	database.ConnectDB()

	r := gin.Default()
	routes.RegisterRoutes(r)
	r.Run()
}

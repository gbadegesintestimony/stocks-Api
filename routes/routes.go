package routes

import (
	"stocksAPI/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	// Define your routes here
	r.GET("/api/stocks/{id}", handlers.GetStock)
	r.GET("/api/stocks", handlers.GetAllStocks)
	r.POST("/api/newstocks", handlers.CreateStock)
	r.PUT("/api/stocks/{id}", handlers.UpdateStock)
	r.DELETE("/api/stocks/{id}", handlers.DeleteStock)

}

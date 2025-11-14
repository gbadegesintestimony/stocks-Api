package handlers

import (
	"net/http"
	"stocksAPI/database"
	"stocksAPI/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

type response struct {
	ID      int64  `json:"id,omitempty"`
	Message string `json:"message,omitempty"`
}

// CreateStock creates a new stock
func CreateStock(c *gin.Context) {
	var stock models.Stock

	if err := c.ShouldBindJSON(&stock); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&stock).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create stock"})
		return
	}

	c.JSON(http.StatusCreated, response{ID: stock.StockID, Message: "Stock created successfully"})
}

// GetAllStocks retrieves all stocks
func GetAllStocks(c *gin.Context) {
	var stocks []models.Stock

	if err := database.DB.Find(&stocks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve stocks"})
		return
	}

	c.JSON(http.StatusOK, stocks)
}

// GetStock retrieves a single stock by ID
func GetStock(c *gin.Context) {
	id := c.Param("id")
	stockID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid stock ID"})
		return
	}

	var stock models.Stock

	if err := database.DB.First(&stock, stockID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stock not found"})
		return
	}

	c.JSON(http.StatusOK, stock)
}

// UpdateStock updates an existing stock
func UpdateStock(c *gin.Context) {
	id := c.Param("id")
	stockID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid stock ID"})
		return
	}

	var stock models.Stock
	stock.StockID = stockID

	if err := c.ShouldBindJSON(&stock); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Model(&stock).Updates(&stock).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update stock"})
		return
	}

	c.JSON(http.StatusOK, response{ID: stock.StockID, Message: "Stock updated successfully"})
}

// DeleteStock deletes a stock by ID
func DeleteStock(c *gin.Context) {
	id := c.Param("id")
	stockID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid stock ID"})
		return
	}

	if err := database.DB.Delete(&models.Stock{}, stockID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete stock"})
		return
	}

	c.JSON(http.StatusOK, response{Message: "Stock deleted successfully"})
}

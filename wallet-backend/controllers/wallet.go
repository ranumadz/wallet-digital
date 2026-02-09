package controllers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func TopUp(c *gin.Context, db *sql.DB) {
	var req struct {
		UserID int64 `json:"user_id"`
		Amount int64 `json:"amount"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	_, err := db.Exec("UPDATE users SET balance = balance + ? WHERE id = ?", req.Amount, req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var balance int64
	db.QueryRow("SELECT balance FROM users WHERE id=?", req.UserID).Scan(&balance)

	c.JSON(http.StatusOK, gin.H{"balance": balance})
}

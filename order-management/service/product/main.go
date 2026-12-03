package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"order-management/config"
	"order-management/model"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil || db.Ping() != nil {
		log.Fatalf("Product DB connection failed: %v", err)
	}
	defer db.Close()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"service": "product-service", "status": "UP"})
	})

	// REST Route: GET /api/products
	r.GET("/api/products", func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(), "SELECT id, name, price FROM products ORDER BY id ASC")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var products []model.Product
		for rows.Next() {
			var p model.Product
			if err := rows.Scan(&p.ID, &p.Name, &p.Price); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			products = append(products, p)
		}

		c.JSON(http.StatusOK, products)
	})

	// REST Route: GET /products/:id
	r.GET("/products/:id", func(c *gin.Context) {
		id := c.Param("id")
		var p model.Product
		err := db.QueryRowContext(c.Request.Context(), "SELECT id, name, price FROM products WHERE id = $1", id).Scan(&p.ID, &p.Name, &p.Price)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, p)
	})

	fmt.Println("Product Service listening on :8082")
	if err := r.Run(":8082"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
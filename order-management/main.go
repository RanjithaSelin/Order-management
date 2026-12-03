package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"order-management/client"
	"order-management/config"
	"order-management/graph"
	"order-management/repository"
	"order-management/service"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/handler"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	// 1. Connect to PostgreSQL
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		log.Fatalf("Database connection configuration error: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("PostgreSQL connection failed: %v", err)
	}

	// 2. Initialize Repositories and Services
	orderRepo := repository.NewSQLOrderRepository(db)
	productClient := client.NewProductClient(cfg.ProductServiceURL)
	orderSvc := service.NewOrderService(orderRepo, productClient)

	// 3. Setup GraphQL Resolver
	resolver, err := graph.NewResolver(orderSvc)
	if err != nil {
		log.Fatalf("GraphQL schema initialization failed: %v", err)
	}

	gqlHandler := handler.New(&handler.Config{
		Schema:     &resolver.Schema,
		Pretty:     true,
		GraphiQL:   true,
		Playground: true,
	})

	r := gin.Default()

	// Health Check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"service": "order-service", "status": "UP"})
	})

	// GraphQL Route
	r.Any("/graphql", gin.WrapH(gqlHandler))

	// REST Route: GET /api/orders
	r.GET("/orders", func(c *gin.Context) {
		orders, err := orderSvc.ListOrders(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, orders)
	})

	// REST Route: GET /api/orders/:id
	r.GET("/api/orders/:id", func(c *gin.Context) {
		var req struct {
			ID int `uri:"id" binding:"required"`
		}
		if err := c.ShouldBindUri(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
			return
		}

		order, err := orderSvc.GetOrder(c.Request.Context(), req.ID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, order)
	})

	fmt.Printf("Order Service listening on :%s\n", cfg.OrderServicePort)
	if err := r.Run(":" + cfg.OrderServicePort); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
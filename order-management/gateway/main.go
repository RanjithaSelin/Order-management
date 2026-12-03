package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"order-management/config"

	"github.com/gin-gonic/gin"
)

func createGinProxy(targetURL string) gin.HandlerFunc {
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		log.Fatalf("Invalid target URL %s: %v", targetURL, err)
	}
	proxy := httputil.NewSingleHostReverseProxy(parsedURL)

	return func(c *gin.Context) {
		c.Request.Host = parsedURL.Host
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

func main() {
	cfg := config.Load()
	r := gin.Default()

	orderProxy := createGinProxy("http://localhost:" + cfg.OrderServicePort)
	productProxy := createGinProxy(cfg.ProductServiceURL)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"service": "api-gateway", "status": "UP"})
	})

	r.Any("/graphql", orderProxy)
	r.Any("/api/orders", orderProxy)
	r.Any("/api/orders/*path", orderProxy)
	r.Any("/api/products", productProxy)
	r.Any("/api/products/*path", productProxy)

	fmt.Printf("API Gateway listening on http://localhost:%s\n", cfg.GatewayPort)
	r.Run(":" + cfg.GatewayPort)
}
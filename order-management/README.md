# Order Management System

A simple microservices application built with Go, GraphQL, Gin, PostgreSQL, and HashiCorp Consul.

---

## Architecture & Ports

- **API Gateway (`:8080`)**: Single entry point that forwards requests to downstream microservices using GraphQL and GraphiQL Playground[cite: 1, 2].
- **Order Microservice (`:8081`)**: Manages order creation, retrieval, and status updates via GraphQL and REST, calling the Product Service over HTTP to fetch pricing and calculate total amounts[cite: 1, 2].
- **Product Microservice (`:8082`)**: Provides product catalog information and pricing details[cite: 2].

---

## Database & Tech Stack

- **PostgreSQL (`:5432`)**: Serves as the database storing the `orders` table (`id`, `customer_id`, `product_id`, `quantity`, `total_amount`, `status`, `created_at`)[cite: 1, 2].
- **Communication**: Inter-service communication uses standard HTTP with strict `3s` timeout contexts to ensure resilience[cite: 1, 2].
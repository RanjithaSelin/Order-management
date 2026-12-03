package service

import (
	"context"
	"errors"
	"time"

	"order-management/client"
	"order-management/model"
	"order-management/repository"
)

type OrderService interface {
	CreateOrder(ctx context.Context, customerID, productID, quantity int) (*model.Order, error)
	GetOrder(ctx context.Context, id int) (*model.Order, error)
	ListOrders(ctx context.Context) ([]*model.Order, error)
	UpdateOrderStatus(ctx context.Context, id int, status model.OrderStatus) (*model.Order, error)
}

type orderService struct {
	repo          repository.OrderRepository
	productClient client.ProductClient
}

func NewOrderService(repo repository.OrderRepository, productClient client.ProductClient) OrderService {
	return &orderService{
		repo:          repo,
		productClient: productClient,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, customerID, productID, quantity int) (*model.Order, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than zero")
	}

	product, err := s.productClient.GetProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	totalAmount := product.Price * float64(quantity)

	newOrder := &model.Order{
		CustomerID:  customerID,
		ProductID:   productID,
		Quantity:    quantity,
		TotalAmount: totalAmount,
		Status:      model.StatusCreated,
		CreatedAt:   time.Now(),
	}

	return s.repo.Create(ctx, newOrder)
}

func (s *orderService) GetOrder(ctx context.Context, id int) (*model.Order, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *orderService) ListOrders(ctx context.Context) ([]*model.Order, error) {
	return s.repo.ListAll(ctx)
}

func (s *orderService) UpdateOrderStatus(ctx context.Context, id int, status model.OrderStatus) (*model.Order, error) {
	if status != model.StatusCreated && status != model.StatusConfirmed && status != model.StatusCancelled {
		return nil, errors.New("invalid status value")
	}
	return s.repo.UpdateStatus(ctx, id, status)
}
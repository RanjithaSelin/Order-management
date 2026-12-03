package graph

import (
	"fmt"

	"order-management/model"
	"order-management/service"

	"github.com/graphql-go/graphql"
)

type Resolver struct {
	OrderService service.OrderService
	Schema       graphql.Schema
}

func NewResolver(orderService service.OrderService) (*Resolver, error) {
	r := &Resolver{OrderService: orderService}

	orderStatusEnum := graphql.NewEnum(graphql.EnumConfig{
		Name: "OrderStatus",
		Values: graphql.EnumValueConfigMap{
			"CREATED":   &graphql.EnumValueConfig{Value: model.StatusCreated},
			"CONFIRMED": &graphql.EnumValueConfig{Value: model.StatusConfirmed},
			"CANCELLED": &graphql.EnumValueConfig{Value: model.StatusCancelled},
		},
	})

	orderType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Order",
		Fields: graphql.Fields{
			"id":          &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"customerId":  &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"productId":   &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"quantity":    &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"totalAmount": &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
			"status":      &graphql.Field{Type: graphql.NewNonNull(orderStatusEnum)},
		},
	})

	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"getOrder": &graphql.Field{
				Type: orderType,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					id := p.Args["id"].(int)
					return r.OrderService.GetOrder(p.Context, id)
				},
			},
			"orders": &graphql.Field{
				Type: graphql.NewList(graphql.NewNonNull(orderType)),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					return r.OrderService.ListOrders(p.Context)
				},
			},
		},
	})

	mutationType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			"createOrder": &graphql.Field{
				Type: orderType,
				Args: graphql.FieldConfigArgument{
					"customerId": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
					"productId":  &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
					"quantity":   &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					cID := p.Args["customerId"].(int)
					pID := p.Args["productId"].(int)
					qty := p.Args["quantity"].(int)
					return r.OrderService.CreateOrder(p.Context, cID, pID, qty)
				},
			},
			"updateOrderStatus": &graphql.Field{
				Type: orderType,
				Args: graphql.FieldConfigArgument{
					"id":     &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
					"status": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					id := p.Args["id"].(int)
					statusStr := p.Args["status"].(string)
					return r.OrderService.UpdateOrderStatus(p.Context, id, model.OrderStatus(statusStr))
				},
			},
		},
	})

	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query:    queryType,
		Mutation: mutationType,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	r.Schema = schema
	return r, nil
}
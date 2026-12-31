package application

import (
	"context"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/order/application"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/order/domain"
	"github.com/google/uuid"
)

type GetOrderUsecase struct {
	repo domain.IOrderRepository
}

func NewGetOrderUsecase(repo domain.IOrderRepository) *GetOrderUsecase {
	return &GetOrderUsecase{
		repo: repo,
	}
}

func (uc *GetOrderUsecase) Execute(ctx context.Context, userID string, orderID uuid.UUID) (*application.OrderDTO, error) {
	order, err := getOwnOrder(ctx, uc.repo, userID, orderID)
	if err != nil {
		return nil, err
	}

	return mapOrderToDTO(order), nil
}

// getOwnOrder returns the order if it belongs to the user. Another user's order gives
// ErrOrderNotFound, the same as a missing one, so callers cannot tell that it exists.
func getOwnOrder(ctx context.Context, repo domain.IOrderRepository, userID string, orderID uuid.UUID) (*domain.Order, error) {
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}

	order, err := repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != parsedUserID {
		return nil, domain.ErrOrderNotFound
	}
	return order, nil
}

func mapOrderToDTO(order *domain.Order) *application.OrderDTO {
	items := make([]application.OrderItemDTO, 0)
	for _, item := range order.Items {
		items = append(items, application.OrderItemDTO{
			ID:                item.ID.String(),
			BookID:            item.BookID.String(),
			BookTitleSnapshot: item.BookTitleSnapshot,
			PriceSnapshot:     item.PriceSnapshot.String(),
			Quantity:          item.Quantity,
			CreatedAt:         item.CreatedAt.String(),
		})
	}

	return &application.OrderDTO{
		ID:          order.ID.String(),
		UserID:      order.UserID.String(),
		Items:       items,
		TotalAmount: order.TotalAmount.String(),
		Status:      string(order.Status),
		ItemCount:   order.GetItemCount(),
		CreatedAt:   order.CreatedAt.String(),
		UpdatedAt:   order.UpdatedAt.String(),
	}
}

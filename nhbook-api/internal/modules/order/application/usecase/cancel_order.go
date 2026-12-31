package application

import (
	"context"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/order/domain"
	"github.com/google/uuid"
)

type CancelOrderUsecase struct {
	repo domain.IOrderRepository
}

func NewCancelOrderUsecase(repo domain.IOrderRepository) *CancelOrderUsecase {
	return &CancelOrderUsecase{
		repo: repo,
	}
}

func (uc *CancelOrderUsecase) Execute(ctx context.Context, userID string, orderID uuid.UUID) error {
	// Get order
	order, err := getOwnOrder(ctx, uc.repo, userID, orderID)
	if err != nil {
		return err
	}

	// Cancel order
	err = order.Cancel()
	if err != nil {
		return err
	}

	// Update status in repository
	return uc.repo.UpdateOrderStatus(ctx, orderID, order.Status)
}

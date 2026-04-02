package sub_services

import (
	"context"
	"time"

	"go-starter/internal/core/domain"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, s *domain.Subscription) (*domain.Subscription, error)
	GetByID(ctx context.Context, id int) (*domain.Subscription, error)
	Update(ctx context.Context, s *domain.Subscription) (*domain.Subscription, error)
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, userID, serviceName string) ([]*domain.Subscription, error)
	TotalCost(ctx context.Context, start, end time.Time, userID, serviceName string) (int64, error)
}

type svc struct {
	repo SubscriptionRepository
}

func NewSubscriptionService(repo SubscriptionRepository) *svc {
	return &svc{repo: repo}
}

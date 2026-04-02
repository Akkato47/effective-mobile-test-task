package sub_services

import (
	"context"

	"go-starter/internal/core/domain"
)

func (s *svc) List(ctx context.Context, userID, serviceName string) ([]*domain.Subscription, error) {
	return s.repo.List(ctx, userID, serviceName)
}

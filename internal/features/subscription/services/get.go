package sub_services

import (
	"context"

	"go-starter/internal/core/domain"
)

func (s *svc) GetByID(ctx context.Context, id int) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

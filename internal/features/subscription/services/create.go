package sub_services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go-starter/internal/core/domain"
)

func (s *svc) Create(ctx context.Context, serviceName string, price int, userID string, startDate time.Time, endDate *time.Time) (*domain.Subscription, error) {
	if endDate != nil && endDate.Before(startDate) {
		return nil, fmt.Errorf("end_date must be after start_date")
	}

	sub := &domain.Subscription{
		ServiceName: serviceName,
		Price:       price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	created, err := s.repo.Create(ctx, sub)
	if err != nil {
		return nil, err
	}

	slog.Info("service: subscription created", slog.Int("id", created.ID), slog.String("user_id", userID))
	return created, nil
}

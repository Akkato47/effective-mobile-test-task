package sub_services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go-starter/internal/core/domain"
)

func (s *svc) Update(ctx context.Context, id int, serviceName string, price int, startDate time.Time, endDate *time.Time) (*domain.Subscription, error) {
	if endDate != nil && endDate.Before(startDate) {
		return nil, fmt.Errorf("end_date must be after start_date")
	}

	sub := &domain.Subscription{
		ID:          id,
		ServiceName: serviceName,
		Price:       price,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	updated, err := s.repo.Update(ctx, sub)
	if err != nil {
		return nil, err
	}

	slog.Info("service: subscription updated", slog.Int("id", id))
	return updated, nil
}

package sub_services

import (
	"context"
	"time"
)

func (s *svc) TotalCost(ctx context.Context, start, end time.Time, userID, serviceName string) (int64, error) {
	return s.repo.TotalCost(ctx, start, end, userID, serviceName)
}

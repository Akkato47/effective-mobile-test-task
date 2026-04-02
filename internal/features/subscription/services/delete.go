package sub_services

import (
	"context"
	"log/slog"
)

func (s *svc) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	slog.Info("service: subscription deleted", slog.Int("id", id))
	return nil
}

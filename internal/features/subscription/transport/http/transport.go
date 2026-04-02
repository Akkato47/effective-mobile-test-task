package sub_handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go-starter/internal/core/domain"
	"go-starter/internal/core/transport/http/server"
)

type SubscriptionService interface {
	Create(ctx context.Context, serviceName string, price int, userID string, startDate time.Time, endDate *time.Time) (*domain.Subscription, error)
	GetByID(ctx context.Context, id int) (*domain.Subscription, error)
	Update(ctx context.Context, id int, serviceName string, price int, startDate time.Time, endDate *time.Time) (*domain.Subscription, error)
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, userID, serviceName string) ([]*domain.Subscription, error)
	TotalCost(ctx context.Context, start, end time.Time, userID, serviceName string) (int64, error)
}

type SubscriptionHandler interface {
	Routes() []server.Route
}

type handler struct {
	service SubscriptionService
}

func NewSubscriptionHandler(service SubscriptionService) SubscriptionHandler {
	return &handler{service: service}
}

func (h *handler) Routes() []server.Route {
	return []server.Route{
		{Method: http.MethodPost, Path: "/", Handler: h.create},
		{Method: http.MethodGet, Path: "/total", Handler: h.totalCost},
		{Method: http.MethodGet, Path: "/", Handler: h.list},
		{Method: http.MethodGet, Path: "/:id", Handler: h.get},
		{Method: http.MethodPut, Path: "/:id", Handler: h.update},
		{Method: http.MethodDelete, Path: "/:id", Handler: h.delete},
	}
}

type CreateRequest struct {
	ServiceName string  `json:"service_name" binding:"required,min=1,max=255"`
	Price       int     `json:"price"        binding:"required,min=1"`
	UserID      string  `json:"user_id"      binding:"required,uuid"`
	StartDate   string  `json:"start_date"   binding:"required"`
	EndDate     *string `json:"end_date"`
}

type UpdateRequest struct {
	ServiceName string  `json:"service_name" binding:"required,min=1,max=255"`
	Price       int     `json:"price"        binding:"required,min=1"`
	StartDate   string  `json:"start_date"   binding:"required"`
	EndDate     *string `json:"end_date"`
}

type SubscriptionResponse struct {
	ID          int     `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

type TotalCostResponse struct {
	Total  int64     `json:"total"`
	Period periodDTO `json:"period"`
}

type periodDTO struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

func parseMonthYear(s string) (time.Time, error) {
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q, expected MM-YYYY", s)
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

func toResponse(s *domain.Subscription) SubscriptionResponse {
	r := SubscriptionResponse{
		ID:          s.ID,
		ServiceName: s.ServiceName,
		Price:       s.Price,
		UserID:      s.UserID,
		StartDate:   s.StartDate.Format("01-2006"),
		CreatedAt:   s.CreatedAt.Format(time.RFC3339),
	}
	if s.EndDate != nil {
		ed := s.EndDate.Format("01-2006")
		r.EndDate = &ed
	}
	return r
}

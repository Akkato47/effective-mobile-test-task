package sub_handlers

import (
	"log/slog"
	"net/http"
	"time"

	"go-starter/internal/core/transport/http/response"

	"github.com/gin-gonic/gin"
)

// create godoc
// @Summary      Create subscription
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        request  body      CreateRequest  true  "Subscription data"
// @Success      201      {object}  response.Response{data=SubscriptionResponse}
// @Failure      400      {object}  response.Response
// @Failure      500      {object}  response.Response
// @Router       /subscriptions [post]
func (h *handler) create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendFailResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		response.SendFailResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	var endDate *time.Time
	if req.EndDate != nil {
		ed, err := parseMonthYear(*req.EndDate)
		if err != nil {
			response.SendFailResponse(c, http.StatusBadRequest, err.Error())
			return
		}
		endDate = &ed
	}

	slog.Info("handler: create subscription", slog.String("user_id", req.UserID), slog.String("service", req.ServiceName))

	sub, err := h.service.Create(c.Request.Context(), req.ServiceName, req.Price, req.UserID, startDate, endDate)
	if err != nil {
		response.SendFailResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, toResponse(sub))
}

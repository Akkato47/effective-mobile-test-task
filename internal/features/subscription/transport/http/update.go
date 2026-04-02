package sub_handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"go-starter/internal/core/transport/http/response"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// update godoc
// @Summary      Update subscription
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id       path      int            true  "Subscription ID"
// @Param        request  body      UpdateRequest  true  "Updated subscription data"
// @Success      200      {object}  response.Response{data=SubscriptionResponse}
// @Failure      400      {object}  response.Response
// @Failure      404      {object}  response.Response
// @Failure      500      {object}  response.Response
// @Router       /subscriptions/{id} [put]
func (h *handler) update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.SendFailResponse(c, http.StatusBadRequest, "invalid id")
		return
	}

	var req UpdateRequest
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

	slog.Info("handler: update subscription", slog.Int("id", id))

	sub, err := h.service.Update(c.Request.Context(), id, req.ServiceName, req.Price, startDate, endDate)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.SendFailResponse(c, http.StatusNotFound, "subscription not found")
			return
		}
		response.SendFailResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, toResponse(sub))
}

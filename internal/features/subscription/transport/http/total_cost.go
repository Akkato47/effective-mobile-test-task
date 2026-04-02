package sub_handlers

import (
	"log/slog"
	"net/http"

	"go-starter/internal/core/transport/http/response"

	"github.com/gin-gonic/gin"
)

// totalCost godoc
// @Summary      Total cost of subscriptions for a period
// @Tags         subscriptions
// @Produce      json
// @Param        start         query     string  true   "Period start (MM-YYYY)"
// @Param        end           query     string  true   "Period end (MM-YYYY)"
// @Param        user_id       query     string  false  "Filter by user ID (UUID)"
// @Param        service_name  query     string  false  "Filter by service name"
// @Success      200           {object}  response.Response{data=TotalCostResponse}
// @Failure      400           {object}  response.Response
// @Failure      500           {object}  response.Response
// @Router       /subscriptions/total [get]
func (h *handler) totalCost(c *gin.Context) {
	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr == "" || endStr == "" {
		response.SendFailResponse(c, http.StatusBadRequest, "start and end query params are required (MM-YYYY)")
		return
	}

	start, err := parseMonthYear(startStr)
	if err != nil {
		response.SendFailResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	end, err := parseMonthYear(endStr)
	if err != nil {
		response.SendFailResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if end.Before(start) {
		response.SendFailResponse(c, http.StatusBadRequest, "end must be after or equal to start")
		return
	}

	userID := c.Query("user_id")
	serviceName := c.Query("service_name")

	slog.Info("handler: total cost",
		slog.String("start", startStr),
		slog.String("end", endStr),
		slog.String("user_id", userID),
		slog.String("service_name", serviceName),
	)

	total, err := h.service.TotalCost(c.Request.Context(), start, end, userID, serviceName)
	if err != nil {
		response.SendFailResponse(c, http.StatusInternalServerError, "internal error")
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, TotalCostResponse{
		Total: total,
		Period: periodDTO{
			Start: startStr,
			End:   endStr,
		},
	})
}

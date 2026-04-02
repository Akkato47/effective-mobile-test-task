package sub_handlers

import (
	"log/slog"
	"net/http"

	"go-starter/internal/core/transport/http/response"

	"github.com/gin-gonic/gin"
)

// list godoc
// @Summary      List subscriptions
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       query     string  false  "Filter by user ID (UUID)"
// @Param        service_name  query     string  false  "Filter by service name"
// @Success      200           {object}  response.Response{data=[]SubscriptionResponse}
// @Failure      500           {object}  response.Response
// @Router       /subscriptions [get]
func (h *handler) list(c *gin.Context) {
	userID := c.Query("user_id")
	serviceName := c.Query("service_name")

	slog.Info("handler: list subscriptions", slog.String("user_id", userID), slog.String("service_name", serviceName))

	subs, err := h.service.List(c.Request.Context(), userID, serviceName)
	if err != nil {
		response.SendFailResponse(c, http.StatusInternalServerError, "internal error")
		return
	}

	result := make([]SubscriptionResponse, 0, len(subs))
	for _, s := range subs {
		result = append(result, toResponse(s))
	}

	response.SendSuccessResponse(c, http.StatusOK, result)
}

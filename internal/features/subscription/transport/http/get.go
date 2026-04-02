package sub_handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"go-starter/internal/core/transport/http/response"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// get godoc
// @Summary      Get subscription by ID
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      int  true  "Subscription ID"
// @Success      200  {object}  response.Response{data=SubscriptionResponse}
// @Failure      400  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /subscriptions/{id} [get]
func (h *handler) get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.SendFailResponse(c, http.StatusBadRequest, "invalid id")
		return
	}

	slog.Info("handler: get subscription", slog.Int("id", id))

	sub, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.SendFailResponse(c, http.StatusNotFound, "subscription not found")
			return
		}
		response.SendFailResponse(c, http.StatusInternalServerError, "internal error")
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, toResponse(sub))
}

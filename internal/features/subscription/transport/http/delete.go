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

// delete godoc
// @Summary      Delete subscription
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      int  true  "Subscription ID"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /subscriptions/{id} [delete]
func (h *handler) delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.SendFailResponse(c, http.StatusBadRequest, "invalid id")
		return
	}

	slog.Info("handler: delete subscription", slog.Int("id", id))

	err = h.service.Delete(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.SendFailResponse(c, http.StatusNotFound, "subscription not found")
			return
		}
		response.SendFailResponse(c, http.StatusInternalServerError, "internal error")
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil)
}

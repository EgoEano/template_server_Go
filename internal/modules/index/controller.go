package module_index

import (
	"api/internal/core/utils"
	"net/http"
)

func newController(svc *service) *controller {
	return &controller{svc: svc}
}

func (c *controller) health(w http.ResponseWriter, r *http.Request) {
	data := c.svc.health(r.Context())

	status := http.StatusOK
	if data.DB != "ok" || data.Redis != "ok" || data.Server != "ok" {
		status = http.StatusServiceUnavailable
	}

	utils.SendJSON(w, status, data, "")
}

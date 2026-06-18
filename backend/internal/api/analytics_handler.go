package api

import (
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) analyticsSummary(w http.ResponseWriter, r *http.Request) {
	days := 30
	if p := r.URL.Query().Get("period"); p != "" {
		p = strings.TrimSuffix(p, "d")
		if d, err := strconv.Atoi(p); err == nil && d > 0 {
			days = d
		}
	}

	summary, err := h.svc.GetAnalytics(r.Context(), days)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": summary})
}

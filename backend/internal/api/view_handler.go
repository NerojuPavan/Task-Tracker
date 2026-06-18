package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tasktracker/backend/internal/models"
)

type viewInput struct {
	Name    string          `json:"name"`
	Filters json.RawMessage `json:"filters"`
	Sort    json.RawMessage `json:"sort"`
}

func (h *Handler) listViews(w http.ResponseWriter, r *http.Request) {
	views, err := h.svc.ListSavedViews(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if views == nil {
		views = []models.SavedView{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": views})
}

func (h *Handler) createView(w http.ResponseWriter, r *http.Request) {
	var input viewInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if input.Filters == nil {
		input.Filters = json.RawMessage("{}")
	}
	if input.Sort == nil {
		input.Sort = json.RawMessage("{}")
	}

	view, err := h.svc.CreateSavedView(r.Context(), input.Name, input.Filters, input.Sort)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{"data": view})
}

func (h *Handler) updateView(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var input viewInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if input.Filters == nil {
		input.Filters = json.RawMessage("{}")
	}
	if input.Sort == nil {
		input.Sort = json.RawMessage("{}")
	}

	view, err := h.svc.UpdateSavedView(r.Context(), id, input.Name, input.Filters, input.Sort)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": view})
}

func (h *Handler) deleteView(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.svc.DeleteSavedView(r.Context(), id); err != nil {
		h.handleServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

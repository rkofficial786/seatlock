package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/rkofficial786/seatlock/internal/store"
)

type VenueHandler struct {
	store *store.VenueStore
}

func NewVenueHandler(store *store.VenueStore) *VenueHandler {
	return &VenueHandler{
		store: store,
	}
}

func (h *VenueHandler) CreateVenue(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string `json:"name"`
		City    string `json:"city"`
		Address string `json:"address"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.City == "" || req.Address == "" {
		http.Error(w, "Name, city and address are required", http.StatusBadRequest)
		return
	}

	venue, err := h.store.Create(r.Context(), req.Name, req.City, req.Address)

	if err != nil {
		slog.Error("create venue failed", "err", err)
		http.Error(w, "Failed to create Venue", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, venue)
}

func (h *VenueHandler) GetVenueById(w http.ResponseWriter, r *http.Request) {

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	venue, err := h.store.GetByID(r.Context(), id)

	if errors.Is(err, store.ErrorNotFound) {
		http.Error(w, "Venue not found", http.StatusNotFound)
		return
	}

	if err != nil {
		slog.Error("get venue failed", "id", id, "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, venue)

}

func (h *VenueHandler) ListVenues(w http.ResponseWriter, r *http.Request) {

	venues, err := h.store.ListAll(r.Context())

	if err != nil {
		slog.Error("list venues failed", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, venues)

}

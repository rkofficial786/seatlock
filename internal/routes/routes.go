package routes

import (
	"net/http"

	"github.com/rkofficial786/seatlock/internal/handlers"
)

func RegisterVenues(mux *http.ServeMux, venue *handlers.VenueHandler) {
	mux.HandleFunc("GET /venues", venue.ListVenues)
	mux.HandleFunc("GET /venues/{id}", venue.GetVenueById)
	mux.HandleFunc("POST /venues", venue.CreateVenue)
}

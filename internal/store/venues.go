package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Venue struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	City      string    `json:"city"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
}

type VenueStore struct {
	dbPool *pgxpool.Pool
}

func NewVenueStore(pool *pgxpool.Pool) *VenueStore {
	return &VenueStore{
		dbPool: pool,
	}
}

func (s *VenueStore) Create(ctx context.Context, name string, city string, address string) (Venue, error) {

	var venue Venue

	query := `INSERT INTO venues(name,city,address) VALUES ($1,$2,$3) RETURNING id,name,city,address,created_at`

	err := s.dbPool.QueryRow(ctx, query, name, city, address).Scan(&venue.ID, &venue.Name, &venue.City, &venue.Address, &venue.CreatedAt)
	if err != nil {
		return Venue{}, fmt.Errorf("failed to create venue:%w", err)
	}

	return venue, nil

}

func (s *VenueStore) GetByID(ctx context.Context, id uuid.UUID) (Venue, error) {

	var venue Venue

	query := `SELECT id,name,city,address,created_at FROM venues WHERE id=$1 AND deleted_at IS NULL`

	err := s.dbPool.QueryRow(ctx, query, id).Scan(&venue.ID, &venue.Name, &venue.City, &venue.Address, &venue.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return Venue{}, ErrorNotFound
	}

	if err != nil {
		return Venue{}, fmt.Errorf("Failed to get venue by id: %w", err)
	}

	return venue, nil

}

func (s *VenueStore) ListAll(ctx context.Context) ([]Venue, error) {

	venues := make([]Venue, 0)

	query := `SELECT id,name,city,address,created_at FROM venues WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 50`

	rows, err := s.dbPool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list venues: %w", err)

	}
	defer rows.Close()

	for rows.Next() {
		var venua Venue

		err := rows.Scan(&venua.ID, &venua.Name, &venua.City, &venua.Address, &venua.CreatedAt)

		if err != nil {
			return nil, fmt.Errorf("failed to scan venue: %w", err)
		}

		venues = append(venues, venua)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("error iterating venues: %w", err)
	}

	return venues, nil

}

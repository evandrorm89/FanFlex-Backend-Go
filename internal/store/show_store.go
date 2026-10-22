package store

import "database/sql"

type Show struct {
	ID        int    `json:"id"`
	VenueID   int    `json:"venue_id"`
	ArtistID  *int   `json:"artist_id"`
	EventDate string `json:"event_date"`
}

type PostgresShowStore struct {
	db *sql.DB
}

func NewPostgresShowStore(db *sql.DB) *PostgresShowStore {
	return &PostgresShowStore{db: db}
}

type ShowStore interface {
	CreateShow(show *Show) (*Show, error)
	GetShowByID(id int) (*Show, error)
}

func (pg *PostgresShowStore) CreateShow(show *Show) (*Show, error) {
	tx, err := pg.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `INSERT INTO shows (venue_id, artist_id, event_date)
	VALUES ($1, $2, $3)
	RETURNING id
	`

	err = tx.QueryRow(query, show.VenueID, show.ArtistID, show.EventDate).Scan(&show.ID)
	if err != nil {
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return show, nil
}

func (pg *PostgresShowStore) GetShowByID(id int) (*Show, error) {
	show := &Show{}
	return show, nil
}

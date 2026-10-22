-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS shows (
    id BIGSERIAL PRIMARY KEY,
    venue_id BIGINT NOT NULL,
    artist_id BIGINT,
    event_date TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_venue
      FOREIGN KEY(venue_id)
      REFERENCES venues(id)
      ON DELETE CASCADE,

    CONSTRAINT fk_artist
      FOREIGN KEY(artist_id)
      REFERENCES artists(id)
      ON DELETE SET NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS shows;
-- +goose StatementEnd

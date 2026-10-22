package store

import (
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v4/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("pgx", "host=localhost user=postgres password=postgres dbname=postgres port=5433 sslmode=disable")
	if err != nil {
		t.Fatalf("opening test db: %v", err)
	}

	err = Migrate(db, "../../migrations/")
	if err != nil {
		t.Fatalf("migrating test db error: %v", err)
	}

	_, err = db.Exec(`TRUNCATE users CASCADE`)
	if err != nil {
		t.Fatalf("truncating tables: %v", err)
	}

	return db
}

func TestCreateUser(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	store := NewPostgresUserStore(db)

	tests := []struct {
		name    string
		user    *User
		wantErr bool
	}{
		{
			name: "valid user",
			user: &User{
				UserName: "oush",
				Email:    "evandro329@hotmail.com",
				Role:     1,
			},
			wantErr: false,
		},
		{
			name: "invalid user",
			user: &User{
				UserName: "oush",
				Email:    "evandro329@hotmail.com",
				Role:     4,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createdUser, err := store.CreateUser(tt.user)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.user.UserName, createdUser.UserName)
			assert.Equal(t, tt.user.Email, createdUser.Email)
			assert.Equal(t, tt.user.PasswordHash, createdUser.PasswordHash)
			assert.Equal(t, tt.user.Role, createdUser.Role)

			retrieved, err := store.GetUserByID(createdUser.ID)
			require.NoError(t, err)

			assert.Equal(t, createdUser.ID, retrieved.ID)
			assert.Equal(t, createdUser.Email, retrieved.Email)
			assert.Equal(t, createdUser.PasswordHash, retrieved.PasswordHash)
			assert.Equal(t, createdUser.Role, retrieved.Role)
		})
	}
}

package auth

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ouzymaulana/wholesale-inventory/backend/internal/platform"
)

// Repository holds every SQL query of the auth feature.
type Repository struct {
	DB *pgxpool.Pool
}

// UserBySession finds the user behind a session hash. Expired sessions,
// inactive users and inactive stores count as "not logged in".
// It returns pgx.ErrNoRows when no valid session matches.
func (r *Repository) UserBySession(ctx context.Context, idHash []byte) (User, error) {
	var u User
	err := r.DB.QueryRow(ctx, `
		select u.id, coalesce(u.store_id, 0), u.name, u.role
		from sessions s
		join users u on u.id = s.user_id
		left join stores st on st.id = u.store_id
		where s.id_hash = $1
		  and s.expires_at > now()
		  and u.active
		  and (u.store_id is null or st.status = 'active')`,
		idHash,
	).Scan(&u.ID, &u.StoreID, &u.Name, &u.Role)
	return u, err
}

// CreateSession stores a new session and returns the token to put in the cookie.
func (r *Repository) CreateSession(ctx context.Context, userID int64) (token string, expires time.Time, err error) {
	token, hash := platform.NewToken()
	expires = time.Now().Add(sessionTTL)
	_, err = r.DB.Exec(ctx,
		`insert into sessions (id_hash, user_id, expires_at) values ($1, $2, $3)`,
		hash, userID, expires,
	)
	return token, expires, err
}

// DeleteSession removes one session. Deleting a session that does not
// exist is not an error: the result is the same, the user is logged out.
func (r *Repository) DeleteSession(ctx context.Context, idHash []byte) error {
	_, err := r.DB.Exec(ctx, `delete from sessions where id_hash = $1`, idHash)
	return err
}

// Register creates a store, its owner and its first location in one transaction.
// It returns the new user's id.
func (r *Repository) Register(ctx context.Context, storeName, ownerName, email, passwordHash string) (int64, error) {
	var userID int64
	err := pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		// 1. Create the store and get its id.
		var storeID int64
		err := tx.QueryRow(ctx,
			`insert into stores (name) values ($1) returning id`,
			storeName,
		).Scan(&storeID)
		if err != nil {
			return err
		}

		// 2. Create the owner of that store and get the user id.
		err = tx.QueryRow(ctx,
			`insert into users (store_id, name, email, password_hash, role)
			 values ($1, $2, $3, $4, 'owner') returning id`,
			storeID, ownerName, email, passwordHash,
		).Scan(&userID)
		if err != nil {
			return err
		}

		// 3. Create the first location. No result needed, so Exec.
		_, err = tx.Exec(ctx,
			`insert into locations (store_id, name) values ($1, 'Toko')`,
			storeID,
		)
		return err
	})
	return userID, err
}

// UserByEmail returns the id, password hash and active flag of the user
// with this email. It returns pgx.ErrNoRows when no user has it.
func (r *Repository) UserByEmail(ctx context.Context, email string) (id int64, passwordHash string, active bool, err error) {
	err = r.DB.QueryRow(ctx,
		`select id, password_hash, active from users where email = $1`,
		email,
	).Scan(&id, &passwordHash, &active)
	return id, passwordHash, active, err
}

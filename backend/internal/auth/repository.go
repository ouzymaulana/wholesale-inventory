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
		select u.id, coalesce(u.store_id, 0), u.name, u.role, u.email_verified_at is not null
		from sessions s
		join users u on u.id = s.user_id
		left join stores st on st.id = u.store_id
		where s.id_hash = $1
		  and s.expires_at > now()
		  and u.active
		  and (u.store_id is null or st.status = 'active')`,
		idHash,
	).Scan(&u.ID, &u.StoreID, &u.Name, &u.Role, &u.EmailVerified)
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

// CreateEmailToken stores a one-time token for an email link and returns the
// token to put in the link. kind is "verify_email" or "reset_password".
func (r *Repository) CreateEmailToken(ctx context.Context, userID int64, kind string, ttl time.Duration) (string, error) {
	token, hash := platform.NewToken()
	_, err := r.DB.Exec(ctx,
		`insert into email_tokens (hash, user_id, kind, expires_at) values ($1, $2, $3, $4)`,
		hash, userID, kind, time.Now().Add(ttl),
	)
	return token, err
}

// VerifyEmail uses a verify_email token and marks the user's email as verified,
// both in one transaction. It returns pgx.ErrNoRows when the token is unknown,
// expired or already used.
func (r *Repository) VerifyEmail(ctx context.Context, tokenHash []byte) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		// Marking the token used and reading it happen in one statement, so two
		// clicks at the same moment cannot both succeed.
		var userID int64
		err := tx.QueryRow(ctx, `
			update email_tokens set used_at = now()
			where hash = $1
			  and kind = 'verify_email'
			  and used_at is null
			  and expires_at > now()
			returning user_id`,
			tokenHash,
		).Scan(&userID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx,
			`update users set email_verified_at = now() where id = $1 and email_verified_at is null`,
			userID,
		)
		return err
	})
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
func (r *Repository) UserByEmail(ctx context.Context, email string) (id int64, passwordHash string, active bool, emailVerified bool, err error) {
	err = r.DB.QueryRow(ctx,
		`select id, password_hash, active, email_verified_at is not null from users where email = $1`,
		email,
	).Scan(&id, &passwordHash, &active, &emailVerified)
	return id, passwordHash, active, emailVerified, err
}

// UserForEmailLink returns what is needed to send a link to this email.
// It returns pgx.ErrNoRows when no user has the email.
func (r *Repository) UserForEmailLink(ctx context.Context, email string) (id int64, name string, active bool, emailVerified bool, err error) {
	err = r.DB.QueryRow(ctx,
		`select id, name, active, email_verified_at is not null from users where email = $1`,
		email,
	).Scan(&id, &name, &active, &emailVerified)
	return id, name, active, emailVerified, err
}

// ResetPassword uses a reset_password token, sets the new password hash and
// logs the user out everywhere, all in one transaction. It returns
// pgx.ErrNoRows when the token is unknown, expired or already used.
func (r *Repository) ResetPassword(ctx context.Context, tokenHash []byte, passwordHash string) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		var userID int64
		err := tx.QueryRow(ctx, `
                        update email_tokens set used_at = now()
                        where hash = $1
                          and kind = 'reset_password'                     
                          and used_at is null
                          and expires_at > now()
                        returning user_id`,
			tokenHash,
		).Scan(&userID)
		if err != nil {
			return err
		}

		// Set the new password.
		_, err = tx.Exec(ctx,
			`update users set password_hash = $1 where id = $2`,
			passwordHash, userID,
		)
		if err != nil {
			return err
		}

		// Invalidate every other reset link of this user, so an older email
		// cannot be used to change the password again.
		_, err = tx.Exec(ctx, `
    			update email_tokens set used_at = now()
                where user_id = $1
                and kind = 'reset_password'
                and used_at is null`,
			userID,
		)
		if err != nil {
			return err
		}

		// Log the user out on every device.
		_, err = tx.Exec(ctx, `delete from sessions where user_id = $1`, userID)
		return err
	})
}

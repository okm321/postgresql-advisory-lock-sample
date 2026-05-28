package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log"
)

var DB *sql.DB

var ErrAdvisoryLockNotAcquired = errors.New("advisory lock not acquired: another session holds the lock")

func TryAdvisoryLock(ctx context.Context, key string) (unlock func() error, err error) {
	conn, err := DB.Conn(ctx)
	if err != nil {
		return nil, err
	}

	var acquired bool
	if err := conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock(hashtext($1))", key).Scan(&acquired); err != nil {
		if closeErr := conn.Close(); closeErr != nil {
			log.Println(closeErr)
		}
		return nil, err
	}
	if !acquired {
		if closeErr := conn.Close(); closeErr != nil {
			log.Println(closeErr)
		}
		return nil, ErrAdvisoryLockNotAcquired
	}

	unlock = func() error {
		defer func() {
			if closeErr := conn.Close(); closeErr != nil {
				log.Println(closeErr)
			}
		}()

		var released bool
		if err := conn.QueryRowContext(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock(hashtext($1))", key).Scan(&released); err != nil {
			return err
		}
		if !released {
			return errors.New("pg_advisory_unlock returned false")
		}
		return nil
	}
	return unlock, nil
}

func AdvisoryLock(ctx context.Context, key string) (unlock func() error, err error) {
	conn, err := DB.Conn(ctx)
	if err != nil {
		return nil, err
	}

	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock(hashtext($1))", key); err != nil {
		if closeErr := conn.Close(); closeErr != nil {
			log.Println(closeErr)
		}
		return nil, err
	}

	unlock = func() error {
		defer func() {
			if closeErr := conn.Close(); closeErr != nil {
				log.Println(closeErr)
			}
		}()

		var released bool
		if err := conn.QueryRowContext(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock(hashtext($1))", key).Scan(&released); err != nil {
			return err
		}
		if !released {
			return errors.New("pg_advisory_unlock returned false")
		}
		return nil
	}
	return unlock, nil
}

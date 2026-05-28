package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log"
)

// DB はパッケージ初期化時に外から設定される *sql.DB
var DB *sql.DB

// ErrAdvisoryLockNotAcquired は別のセッションがロックを保持している場合に返される。
var ErrAdvisoryLockNotAcquired = errors.New("advisory lock not acquired: another session holds the lock")

// TryAdvisoryLock セッションレベルのadvisory lockの取得を試みる。
func TryAdvisoryLock(ctx context.Context, key string) (unlock func() error, err error) {
	// lock と unlock で同じコネクションを使う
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
	// ロックが取れなかったら専用エラーを返して即終了する
	if !acquired {
		if closeErr := conn.Close(); closeErr != nil {
			log.Println(closeErr)
		}
		return nil, ErrAdvisoryLockNotAcquired
	}

	unlock = func() error {
		// エラーパス含めて conn を必ず返却する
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

// AdvisoryLock セッションレベルのadvisory lockを取得する (取れるまでブロックする)。
func AdvisoryLock(ctx context.Context, key string) (unlock func() error, err error) {
	// lock と unlock で同じコネクションを使う
	conn, err := DB.Conn(ctx)
	if err != nil {
		return nil, err
	}

	// pg_advisory_lock は取得できるまでブロックする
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

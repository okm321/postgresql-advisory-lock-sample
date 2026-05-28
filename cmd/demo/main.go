package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"sync"
	"time"

	_ "github.com/lib/pq"

	"github.com/okm321/postgresql-advisory-lock-sample/postgres"
)

const lockKey = "demo:job"

func main() {
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/sample?sslmode=disable"
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	postgres.DB = db

	ctx := context.Background()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Println("[A] AdvisoryLock を呼ぶ...")
		unlock, err := postgres.AdvisoryLock(ctx, lockKey)
		if err != nil {
			log.Printf("[A] AdvisoryLock error: %v", err)
			return
		}
		log.Println("[A] ロック取得 ✅")
		time.Sleep(5 * time.Second)
		if err := unlock(); err != nil {
			log.Printf("[A] unlock error: %v", err)
		}
		log.Println("[A] 解放")
	}()

	time.Sleep(500 * time.Millisecond)

	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Println("[B] TryAdvisoryLock を呼ぶ...")
		unlock, err := postgres.TryAdvisoryLock(ctx, lockKey)
		if errors.Is(err, postgres.ErrAdvisoryLockNotAcquired) {
			log.Println("[B] 取れなかったのでスキップ ❌")
			return
		}
		if err != nil {
			log.Printf("[B] TryAdvisoryLock error: %v", err)
			return
		}
		log.Println("[B] ロック取得 ✅")
		if err := unlock(); err != nil {
			log.Printf("[B] unlock error: %v", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Println("[C] AdvisoryLock を呼ぶ (待つ)...")
		unlock, err := postgres.AdvisoryLock(ctx, lockKey)
		if err != nil {
			log.Printf("[C] AdvisoryLock error: %v", err)
			return
		}
		log.Println("[C] ロック取得 ✅ (A の解放を待った)")
		if err := unlock(); err != nil {
			log.Printf("[C] unlock error: %v", err)
		}
	}()

	wg.Wait()
	log.Println("done")
}

package db

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=postgres password=postgres dbname=social_media_lab sslmode=disable"
	}

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open db: %w", err)
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(10)
	DB.SetConnMaxLifetime(5 * time.Minute)

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping db: %w", err)
	}

	log.Println("Connected to PostgreSQL")
	return nil
}

func RunMigrations() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id          BIGSERIAL PRIMARY KEY,
			username    VARCHAR(50) NOT NULL UNIQUE,
			email       VARCHAR(255) NOT NULL UNIQUE,
			bio         TEXT,
			created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
			is_active   BOOLEAN NOT NULL DEFAULT TRUE
		)`,
		`CREATE TABLE IF NOT EXISTS posts (
			id          BIGSERIAL PRIMARY KEY,
			user_id     BIGINT NOT NULL REFERENCES users(id),
			content     TEXT NOT NULL,
			like_count  INT NOT NULL DEFAULT 0,
			created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
			is_deleted  BOOLEAN NOT NULL DEFAULT FALSE
		)`,
		`CREATE TABLE IF NOT EXISTS likes (
			id          BIGSERIAL PRIMARY KEY,
			user_id     BIGINT NOT NULL REFERENCES users(id),
			post_id     BIGINT NOT NULL REFERENCES posts(id),
			created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
			UNIQUE(user_id, post_id)
		)`,
		`CREATE TABLE IF NOT EXISTS follows (
			id              BIGSERIAL PRIMARY KEY,
			follower_id     BIGINT NOT NULL REFERENCES users(id),
			following_id    BIGINT NOT NULL REFERENCES users(id),
			created_at      TIMESTAMP NOT NULL DEFAULT NOW(),
			UNIQUE(follower_id, following_id)
		)`,
		`CREATE TABLE IF NOT EXISTS benchmark_results (
			id              BIGSERIAL PRIMARY KEY,
			query_name      VARCHAR(100) NOT NULL,
			version         VARCHAR(20) NOT NULL,
			duration_ms     FLOAT NOT NULL,
			explain_output  TEXT,
			run_at          TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
	}

	for _, m := range migrations {
		if _, err := DB.Exec(m); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	log.Println("Migrations complete")
	return nil
}

// Seed generates 1M+ rows of realistic social media data
func Seed() error {
	log.Println("Seeding database — this takes 2-3 minutes...")

	const (
		numUsers   = 50000
		numPosts   = 500000
		numLikes   = 1000000
		numFollows = 300000
	)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Seed users
	log.Println("Seeding users...")
	tx, _ := DB.Begin()
	stmt, _ := tx.Prepare(`INSERT INTO users (username, email, bio, created_at, is_active)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`)
	bios := []string{"Love coding", "Coffee addict", "Building cool stuff", "Open source enthusiast", ""}
	for i := 1; i <= numUsers; i++ {
		createdAt := time.Now().Add(-time.Duration(rng.Intn(730)) * 24 * time.Hour)
		stmt.Exec(
			fmt.Sprintf("user_%d", i),
			fmt.Sprintf("user_%d@example.com", i),
			bios[rng.Intn(len(bios))],
			createdAt,
			rng.Float32() > 0.05,
		)
		if i%5000 == 0 {
			log.Printf("  users: %d/%d", i, numUsers)
		}
	}
	stmt.Close()
	tx.Commit()

	// Seed posts
	log.Println("Seeding posts...")
	tx, _ = DB.Begin()
	stmt, _ = tx.Prepare(`INSERT INTO posts (user_id, content, created_at, is_deleted)
		VALUES ($1, $2, $3, $4)`)
	contents := []string{
		"Just shipped a new feature!",
		"Working on something exciting...",
		"Great day for coding",
		"PostgreSQL indexes are amazing",
		"Learning Go today",
		"Open source is the future",
		"New blog post coming soon",
		"Debugging is half the job",
	}
	for i := 1; i <= numPosts; i++ {
		createdAt := time.Now().Add(-time.Duration(rng.Intn(365)) * 24 * time.Hour)
		stmt.Exec(
			rng.Intn(numUsers)+1,
			contents[rng.Intn(len(contents))],
			createdAt,
			rng.Float32() < 0.02,
		)
		if i%50000 == 0 {
			log.Printf("  posts: %d/%d", i, numPosts)
		}
	}
	stmt.Close()
	tx.Commit()

	// Seed likes
	log.Println("Seeding likes...")
	tx, _ = DB.Begin()
	stmt, _ = tx.Prepare(`INSERT INTO likes (user_id, post_id, created_at)
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`)
	for i := 1; i <= numLikes; i++ {
		createdAt := time.Now().Add(-time.Duration(rng.Intn(300)) * 24 * time.Hour)
		stmt.Exec(rng.Intn(numUsers)+1, rng.Intn(numPosts)+1, createdAt)
		if i%100000 == 0 {
			log.Printf("  likes: %d/%d", i, numLikes)
		}
	}
	stmt.Close()
	tx.Commit()

	// Update like_count cache
	log.Println("Updating like counts...")
	DB.Exec(`UPDATE posts p SET like_count = (SELECT COUNT(*) FROM likes l WHERE l.post_id = p.id)`)

	// Seed follows
	log.Println("Seeding follows...")
	tx, _ = DB.Begin()
	stmt, _ = tx.Prepare(`INSERT INTO follows (follower_id, following_id, created_at)
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`)
	for i := 1; i <= numFollows; i++ {
		follower := rng.Intn(numUsers) + 1
		following := rng.Intn(numUsers) + 1
		if follower == following {
			continue
		}
		createdAt := time.Now().Add(-time.Duration(rng.Intn(500)) * 24 * time.Hour)
		stmt.Exec(follower, following, createdAt)
		if i%50000 == 0 {
			log.Printf("  follows: %d/%d", i, numFollows)
		}
	}
	stmt.Close()
	tx.Commit()

	log.Println("Seeding complete!")
	return nil
}

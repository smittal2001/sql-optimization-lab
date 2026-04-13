package benchmarks

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

type BenchmarkResult struct {
	QueryName     string    `json:"query_name"`
	Version       string    `json:"version"` // "unoptimized" or "optimized"
	DurationMs    float64   `json:"duration_ms"`
	ExplainOutput string    `json:"explain_output"`
	RunAt         time.Time `json:"run_at"`
}

type QueryPair struct {
	Name        string
	Description string
	Unoptimized string
	Optimized   string
}

// All benchmark query pairs - before and after optimization
var QueryPairs = []QueryPair{
	{
		Name:        "user_feed",
		Description: "Get posts from users I follow, ordered by recency",
		// BAD: No indexes on follows.follower_id or posts.user_id
		// Full sequential scan on both tables
		Unoptimized: `
			SELECT p.id, p.content, p.created_at, u.username,
				(SELECT COUNT(*) FROM likes l WHERE l.post_id = p.id) AS like_count
			FROM posts p
			JOIN users u ON u.id = p.user_id
			WHERE p.user_id IN (
				SELECT following_id FROM follows WHERE follower_id = 1
			)
			AND p.is_deleted = FALSE
			ORDER BY p.created_at DESC
			LIMIT 20
		`,
		// GOOD: Uses composite index on (user_id, created_at DESC)
		// Uses partial index (WHERE is_deleted = FALSE)
		// Uses cached like_count instead of correlated subquery
		Optimized: `
			SELECT p.id, p.content, p.created_at, u.username, p.like_count
			FROM posts p
			JOIN users u ON u.id = p.user_id
			JOIN follows f ON f.following_id = p.user_id
			WHERE f.follower_id = 1
			AND p.is_deleted = FALSE
			ORDER BY p.created_at DESC
			LIMIT 20
		`,
	},
	{
		Name:        "follower_count",
		Description: "Count followers for a given user",
		Unoptimized: `
			SELECT COUNT(*) FROM follows WHERE following_id = 1
		`,
		// After index on following_id, this becomes an index scan
		Optimized: `
			SELECT COUNT(*) FROM follows WHERE following_id = 1
		`,
	},
	{
		Name:        "top_posts_by_engagement",
		Description: "Get top 10 most liked posts in the last 30 days",
		// BAD: COUNT(likes) for every post, no date index
		Unoptimized: `
			SELECT p.id, p.content, u.username, COUNT(l.id) AS likes
			FROM posts p
			JOIN users u ON u.id = p.user_id
			LEFT JOIN likes l ON l.post_id = p.id
			WHERE p.created_at > NOW() - INTERVAL '30 days'
			AND p.is_deleted = FALSE
			GROUP BY p.id, p.content, u.username
			ORDER BY likes DESC
			LIMIT 10
		`,
		// GOOD: Uses cached like_count, composite index prunes rows
		Optimized: `
			SELECT p.id, p.content, u.username, p.like_count
			FROM posts p
			JOIN users u ON u.id = p.user_id
			WHERE p.created_at > NOW() - INTERVAL '30 days'
			AND p.is_deleted = FALSE
			ORDER BY p.like_count DESC
			LIMIT 10
		`,
	},
	{
		Name:        "user_search",
		Description: "Search user by exact username",
		// BAD: No index on username, full scan
		Unoptimized: `
			SELECT id, username, email, created_at FROM users
			WHERE username = 'user_12345'
		`,
		// GOOD: Covering index on username INCLUDE (id, created_at)
		// Index-only scan, never touches heap
		Optimized: `
			SELECT id, username, created_at FROM users
			WHERE username = 'user_12345'
		`,
	},
	{
		Name:        "posts_by_date_range",
		Description: "Get all posts from a specific user in a date range",
		// BAD: Sequential scan, no composite index
		Unoptimized: `
			SELECT id, content, created_at, like_count
			FROM posts
			WHERE user_id = 42
			AND created_at BETWEEN '2024-01-01' AND '2024-06-01'
			AND is_deleted = FALSE
			ORDER BY created_at DESC
		`,
		// GOOD: Composite index on (user_id, created_at DESC)
		// Partial index excludes deleted posts
		Optimized: `
			SELECT id, content, created_at, like_count
			FROM posts
			WHERE user_id = 42
			AND created_at BETWEEN '2024-01-01' AND '2024-06-01'
			AND is_deleted = FALSE
			ORDER BY created_at DESC
		`,
	},
}

// RunBenchmarks executes all query pairs and stores results
func RunBenchmarks(db *sql.DB) ([]BenchmarkResult, error) {
	var results []BenchmarkResult

	for _, pair := range QueryPairs {
		log.Printf("Benchmarking: %s", pair.Name)

		// Run unoptimized (3 times, take median)
		unoptDuration, unoptExplain, err := runQuery(db, pair.Unoptimized, 3)
		if err != nil {
			log.Printf("Error running unoptimized %s: %v", pair.Name, err)
			continue
		}

		unoptResult := BenchmarkResult{
			QueryName:     pair.Name,
			Version:       "unoptimized",
			DurationMs:    unoptDuration,
			ExplainOutput: unoptExplain,
			RunAt:         time.Now(),
		}
		results = append(results, unoptResult)
		saveResult(db, unoptResult)

		// Apply optimizations
		applyOptimizations(db)

		// Run optimized (3 times, take median)
		optDuration, optExplain, err := runQuery(db, pair.Optimized, 3)
		if err != nil {
			log.Printf("Error running optimized %s: %v", pair.Name, err)
			continue
		}

		optResult := BenchmarkResult{
			QueryName:     pair.Name,
			Version:       "optimized",
			DurationMs:    optDuration,
			ExplainOutput: optExplain,
			RunAt:         time.Now(),
		}
		results = append(results, optResult)
		saveResult(db, optResult)
	}

	return results, nil
}

func runQuery(db *sql.DB, query string, runs int) (float64, string, error) {
	var durations []float64

	// Get EXPLAIN ANALYZE output
	explainQuery := "EXPLAIN (ANALYZE, BUFFERS, FORMAT TEXT) " + query
	var explainOutput strings.Builder
	rows, err := db.Query(explainQuery)
	if err != nil {
		return 0, "", fmt.Errorf("explain failed: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var line string
		rows.Scan(&line)
		explainOutput.WriteString(line + "\n")
	}

	// Run multiple times and take median
	for i := 0; i < runs; i++ {
		start := time.Now()
		rows, err := db.Query(query)
		if err != nil {
			return 0, "", err
		}
		// Exhaust rows
		for rows.Next() {
		}
		rows.Close()
		durations = append(durations, float64(time.Since(start).Milliseconds()))
	}

	// Return median
	median := durations[len(durations)/2]
	return median, explainOutput.String(), nil
}

func applyOptimizations(db *sql.DB) {
	optimizations := []string{
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_posts_user_id ON posts(user_id)`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_likes_post_id ON likes(post_id)`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_likes_user_id ON likes(user_id)`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_follows_follower_id ON follows(follower_id)`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_follows_following_id ON follows(following_id)`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_posts_user_created ON posts(user_id, created_at DESC) WHERE is_deleted = FALSE`,
		`CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_username_covering ON users(username) INCLUDE (id, created_at)`,
	}
	for _, opt := range optimizations {
		if _, err := db.Exec(opt); err != nil {
			log.Printf("Optimization warning: %v", err)
		}
	}
}

func saveResult(db *sql.DB, r BenchmarkResult) {
	db.Exec(`INSERT INTO benchmark_results (query_name, version, duration_ms, explain_output, run_at)
		VALUES ($1, $2, $3, $4, $5)`,
		r.QueryName, r.Version, r.DurationMs, r.ExplainOutput, r.RunAt)
}

// GetLatestResults returns the most recent benchmark run results
func GetLatestResults(db *sql.DB) ([]BenchmarkResult, error) {
	rows, err := db.Query(`
		SELECT DISTINCT ON (query_name, version)
			query_name, version, duration_ms, explain_output, run_at
		FROM benchmark_results
		ORDER BY query_name, version, run_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []BenchmarkResult
	for rows.Next() {
		var r BenchmarkResult
		rows.Scan(&r.QueryName, &r.Version, &r.DurationMs, &r.ExplainOutput, &r.RunAt)
		results = append(results, r)
	}
	return results, nil
}

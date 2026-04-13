-- Migration 002: Apply all optimizations
-- Run this after benchmarking the unoptimized state

-- ============================================================
-- OPTIMIZATION 1: B-tree indexes on foreign keys
-- Without these, any JOIN on user_id or post_id does a full scan
-- ============================================================
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_posts_user_id
    ON posts(user_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_likes_post_id
    ON likes(post_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_likes_user_id
    ON likes(user_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_follows_follower_id
    ON follows(follower_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_follows_following_id
    ON follows(following_id);

-- ============================================================
-- OPTIMIZATION 2: Composite index for user feed query
-- Query: "Get posts by users I follow, ordered by created_at DESC"
-- Composite on (user_id, created_at DESC) allows index-only scan
-- Column order matters: user_id filters first, created_at sorts
-- ============================================================
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_posts_user_created
    ON posts(user_id, created_at DESC)
    WHERE is_deleted = FALSE; -- partial index: skip deleted posts

-- ============================================================
-- OPTIMIZATION 3: Partial index for active users only
-- Filters on is_active = TRUE are very common; deleted/inactive
-- users make up a small % but bloat a full index
-- ============================================================
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_active
    ON users(id)
    WHERE is_active = TRUE;

-- ============================================================
-- OPTIMIZATION 4: Covering index for username search
-- Includes username + id so lookup never hits the heap
-- This is an index-only scan
-- ============================================================
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_username_covering
    ON users(username) INCLUDE (id, created_at);

-- ============================================================
-- OPTIMIZATION 5: Denormalization - add like_count cache to posts
-- Instead of COUNT(likes) on every feed query, maintain a counter
-- Trades write overhead for massive read speedup
-- ============================================================
ALTER TABLE posts ADD COLUMN IF NOT EXISTS like_count INT NOT NULL DEFAULT 0;

-- Backfill existing counts
UPDATE posts p
SET like_count = (
    SELECT COUNT(*) FROM likes l WHERE l.post_id = p.id
);

-- ============================================================
-- OPTIMIZATION 6: Table partitioning on posts by created_at
-- Queries filtering by date range only scan relevant partitions
-- ============================================================
-- Note: Partitioning requires recreating the table.
-- In a real migration this would be done with pg_partman or
-- a blue/green deployment. Here we create a partitioned version
-- as posts_partitioned for demonstration.

CREATE TABLE IF NOT EXISTS posts_partitioned (
    id          BIGSERIAL,
    user_id     BIGINT NOT NULL,
    content     TEXT NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    is_deleted  BOOLEAN NOT NULL DEFAULT FALSE,
    like_count  INT NOT NULL DEFAULT 0
) PARTITION BY RANGE (created_at);

CREATE TABLE IF NOT EXISTS posts_2023
    PARTITION OF posts_partitioned
    FOR VALUES FROM ('2023-01-01') TO ('2024-01-01');

CREATE TABLE IF NOT EXISTS posts_2024
    PARTITION OF posts_partitioned
    FOR VALUES FROM ('2024-01-01') TO ('2025-01-01');

CREATE TABLE IF NOT EXISTS posts_2025
    PARTITION OF posts_partitioned
    FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');

-- Copy data into partitioned table
INSERT INTO posts_partitioned SELECT id, user_id, content, created_at, is_deleted, like_count FROM posts;

-- Add indexes to partitioned table
CREATE INDEX IF NOT EXISTS idx_posts_part_user_created
    ON posts_partitioned(user_id, created_at DESC);

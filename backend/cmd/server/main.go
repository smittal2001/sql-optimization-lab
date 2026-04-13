package main

import (
	"flag"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/smittal2001/sql-optimization-lab/internal/api"
	"github.com/smittal2001/sql-optimization-lab/internal/benchmarks"
	"github.com/smittal2001/sql-optimization-lab/internal/db"
)

func main() {
	seed := flag.Bool("seed", false, "Seed the database with test data")
	benchmark := flag.Bool("benchmark", false, "Run all benchmarks and exit")
	flag.Parse()

	// Connect to DB
	if err := db.Connect(); err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}

	// Run migrations
	if err := db.RunMigrations(); err != nil {
		log.Fatalf("Migrations failed: %v", err)
	}

	// Seed if flag passed
	if *seed {
		if err := db.Seed(); err != nil {
			log.Fatalf("Seeding failed: %v", err)
		}
		log.Println("Seeding complete. Run without --seed to start the server.")
		return
	}

	// Benchmark mode
	if *benchmark {
		results, err := benchmarks.RunBenchmarks(db.DB)
		if err != nil {
			log.Fatalf("Benchmarks failed: %v", err)
		}
		log.Printf("\n=== BENCHMARK RESULTS ===")
		for _, r := range results {
			log.Printf("[%s] %s: %.2fms", r.Version, r.QueryName, r.DurationMs)
		}
		return
	}

	// Start HTTP server
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST"},
		AllowHeaders: []string{"Content-Type"},
	}))

	api.SetupRoutes(r)

	log.Println("Server running on :8080")
	r.Run(":8080")
}

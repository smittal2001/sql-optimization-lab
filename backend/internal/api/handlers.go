package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/smittal2001/sql-optimization-lab/internal/benchmarks"
	"github.com/smittal2001/sql-optimization-lab/internal/db"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/benchmarks/run", runBenchmarks)
		api.GET("/benchmarks/results", getResults)
		api.GET("/benchmarks/queries", getQueryInfo)
		api.GET("/health", healthCheck)
	}
}

func runBenchmarks(c *gin.Context) {
	results, err := benchmarks.RunBenchmarks(db.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": results, "count": len(results)})
}

func getResults(c *gin.Context) {
	results, err := benchmarks.GetLatestResults(db.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": results})
}

func getQueryInfo(c *gin.Context) {
	type QueryInfo struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Unoptimized string `json:"unoptimized"`
		Optimized   string `json:"optimized"`
	}
	var info []QueryInfo
	for _, q := range benchmarks.QueryPairs {
		info = append(info, QueryInfo{
			Name:        q.Name,
			Description: q.Description,
			Unoptimized: q.Unoptimized,
			Optimized:   q.Optimized,
		})
	}
	c.JSON(http.StatusOK, gin.H{"queries": info})
}

func healthCheck(c *gin.Context) {
	if err := db.DB.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

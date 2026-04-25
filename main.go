package main

import (
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requestCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests",
			Buckets: []float64{0.05, 0.1, 0.25, 0.5, 0.75, 1.0, 1.25, 1.5, 2.5, 5.0},
		},
		[]string{"method", "endpoint"},
	)
)

func main() {
	prometheus.MustRegister(requestCount)
	prometheus.MustRegister(requestDuration)

	ge := gin.Default()

	// middleware for prometheus
	ge.Use(func(c *gin.Context) {
		start := time.Now()

		c.Next() // calls the endpoint handler

		duration := time.Since(start).Seconds()

		status := strconv.Itoa(c.Writer.Status())

		requestCount.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
			status,
		).Inc() // count

		requestDuration.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
		).Observe(duration) // duration
	})

	// expose metrics
	ge.GET("/metrics", gin.WrapH(promhttp.Handler()))

	ge.GET("/user/:id", func(c *gin.Context) {
		userId, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user Id"})
			return
		}

		if userId <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "User Id cannot be < 0"})
			return
		}

		time.Sleep(time.Duration(1000+rand.IntN(100)) * time.Millisecond)

		c.JSON(http.StatusOK, gin.H{"id": userId})
	})

	ge.POST("/user", func(c *gin.Context) {
		type requestBody struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
		}

		var body requestBody

		if err := c.BindJSON(&body); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		time.Sleep(time.Duration(200+rand.IntN(10)) * time.Millisecond)

		c.JSON(http.StatusOK, gin.H{"id": body.Id, "name": body.Name})
	})

	ge.Run(":5001")
}

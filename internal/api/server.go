/*
 * ZK Vote - Zero-Knowledge Voting System
 * Copyright (c) 2024 JoSoft
 *
 * This program is free software; you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation; either version 2 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 */

package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JoSoft/zkvote/internal/service"
	"github.com/gin-gonic/gin"
)

// Server represents the HTTP server
type Server struct {
	router  *gin.Engine
	handler *Handler
	port    string
}

// NewServer creates a new HTTP server
func NewServer(electionService *service.ElectionService, votingService *service.VotingService, tallyService *service.TallyService, port string) *Server {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(CORSMiddleware())
	router.Use(LoggerMiddleware())

	handler := NewHandler(electionService, votingService, tallyService)

	// Register routes
	api := router.Group("/api")
	{
		api.GET("/health", handler.HealthCheck)

		// Elections
		api.POST("/elections", handler.CreateElection)
		api.GET("/elections", handler.ListElections)
		api.GET("/elections/:id", handler.GetElection)
		api.POST("/elections/:id/register", handler.RegisterVoter)
		api.POST("/elections/:id/vote", handler.CastVote)
		api.POST("/elections/:id/tally", handler.ComputeTally)
		api.GET("/elections/:id/results", handler.GetResults)
		api.GET("/elections/:id/verify", handler.VerifyElection)
	}

	// Serve static files for web UI (if exists)
	router.Static("/web", "./web")
	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/web/index.html")
	})

	return &Server{
		router:  router,
		handler: handler,
		port:    port,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	srv := &http.Server{
		Addr:    ":" + s.port,
		Handler: s.router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting ZK Vote server on port %s\n", s.port)
		log.Printf("API available at http://localhost:%s/api\n", s.port)
		log.Printf("Web UI available at http://localhost:%s\n", s.port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	log.Println("Server exited")
	return nil
}

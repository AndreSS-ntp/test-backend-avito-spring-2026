package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/app"
	"github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/config"
	bookingrepo "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/repository/booking"
	roomrepo "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/repository/room"
	schedulerepo "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/repository/schedule"
	slotrepo "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/repository/slot"
	bookingservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/booking"
	roomservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/room"
	scheduleservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/schedule"
	slotservice "github.com/internships-backend/test-backend-AndreSS-ntp/MeetRoomsBooker/internal/service/slot"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	pool, err := pgxpool.New(context.Background(), config.DBURL)
	if err != nil {
		log.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	for i := range 10 {
		if err := pool.Ping(context.Background()); err == nil {
			break
		} else if i == 9 {
			log.Error("database not reachable", "err", err)
			os.Exit(1)
		} else {
			log.Warn("waiting for database...", "attempt", i+1)
			time.Sleep(2 * time.Second)
		}
	}

	roomRepo := roomrepo.New(pool)
	scheduleRepo := schedulerepo.New(pool)
	slotRepo := slotrepo.New(pool)
	bookingRepo := bookingrepo.New(pool)

	roomSvc := roomservice.New(roomRepo)
	scheduleSvc := scheduleservice.New(scheduleRepo)
	slotSvc := slotservice.New(slotRepo)
	bookingSvc := bookingservice.New(bookingRepo)

	application := app.New(roomSvc, scheduleSvc, slotSvc, bookingSvc, config.JWTSecret, log)

	server := &http.Server{
		Addr:         config.Addr,
		Handler:      application.Routes(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		log.Info("server starting", "addr", config.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-stop
	log.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Error("shutdown error", "err", err)
	}
	log.Info("server stopped")
}

package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/vishal567vicky-ctrl/medislot-clinic/config"
	"github.com/vishal567vicky-ctrl/medislot-clinic/handlers"
	"github.com/vishal567vicky-ctrl/medislot-clinic/middleware"
)

func main() {
	cfg := config.Load()
	if err := config.ConnectDB(); err != nil {
		log.Printf("[DB] Connection warning: %v", err)
	}
	_ = config.ConnectRedis()

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		handlers.RespondJSON(w, 200, map[string]interface{}{"success": true, "status": "ok"})
	})

	r.Post("/api/auth/register", handlers.Register)
	r.Post("/api/auth/login", handlers.Login)
	r.Post("/api/upload", handlers.UploadImage)

	r.Get("/api/doctors", handlers.ListDoctors)
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Post("/api/appointments", handlers.CreateAppointment)
		r.With(middleware.AdminOnly).Post("/api/doctors", handlers.CreateDoctor)
		r.With(middleware.AdminOnly).Put("/api/doctors/{id}", handlers.UpdateDoctor)
		r.With(middleware.AdminOnly).Delete("/api/doctors/{id}", handlers.DeleteDoctor)
		r.With(middleware.AdminOnly).Get("/api/admin/records", handlers.ListAppointments)
		r.With(middleware.AdminOnly).Put("/api/appointments/{id}/status", handlers.UpdateAppointmentStatus)
		r.With(middleware.AdminOnly).Get("/api/admin/users", handlers.ListAdminUsers)
		r.With(middleware.AdminOnly).Post("/api/admin/users/{id}/reset-password", handlers.ResetUserPassword)
		r.With(middleware.AdminOnly).Get("/api/admin/audit", handlers.GetAuditLogs)
		r.With(middleware.SuperAdminOnly).Post("/api/admin/admins", handlers.CreateAdminUser)
		r.With(middleware.SuperAdminOnly).Delete("/api/admin/admins/{id}", handlers.DeleteAdminUser)
	})

	log.Printf("MediSlot Clinic API running on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}

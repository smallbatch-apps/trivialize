package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/smallbatch-apps/trivialize/backend/billing"
	"github.com/smallbatch-apps/trivialize/backend/database"
	appMiddleware "github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/routes"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

func health(w http.ResponseWriter, r *http.Request) {
	if err := database.Database.Pool.Ping(r.Context()); err != nil {
		http.Error(w, "database unreachable", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok"))
}

func setupRoutes(billingClient *billing.Client) *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Routes
	r.Get("/api/health", health)

	// unauthenticated so <img>/<audio> can load uploads directly
	fileServer := http.FileServer(http.Dir(routes.UploadDir()))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", fileServer))

	// unauthed routes
	r.Post("/api/login", routes.LoginUser)
	r.Post("/api/demo-login", routes.DemoLogin)
	r.Post("/api/signup", routes.SignupUser)
	r.Post("/api/webhooks/dodo", routes.Billing{Client: billingClient}.DodoWebhook)
	r.Post("/api/auth/callbacks/{provider}", routes.AuthenticateSocialUser)

	// Protected routes
	r.Route("/api", func(r chi.Router) {
		r.Use(appMiddleware.JWTAuthMiddleware)

		// SSO routes (admin only)
		r.Group(func(r chi.Router) {
			r.Use(appMiddleware.RequireAdmin)
			r.Get("/accounts", routes.GetAccounts)
			r.Post("/accounts", routes.CreateAccount)
			r.Get("/users", routes.GetUsers)
		})

		billingRoutes := routes.Billing{Client: billingClient}
		r.Get("/billing", billingRoutes.GetBilling)
		r.Post("/billing/checkout", billingRoutes.CreateCheckout)
		r.Post("/billing/portal", billingRoutes.CreatePortal)

		r.Group(func(r chi.Router) {
			r.Use(appMiddleware.RequireSubscription(services.NewSubscriptionService().GetForCompany))

			// questions
			r.Post("/questions", routes.CreateQuestion)
			r.Get("/questions", routes.GetQuestions)
			r.Get("/questions/{id}", routes.GetQuestion)
			r.Patch("/questions/{id}", routes.UpdateQuestion)
			r.Delete("/questions/{id}", routes.DeleteQuestion)

			// tags
			r.Get("/tags", routes.GetTags)
			r.Post("/question_tags", routes.SetQuestionTags)
			r.Post("/round_tags", routes.SetRoundTags)

			// answers
			r.Post("/answers", routes.CreateAnswer)
			r.Patch("/answers/{id}", routes.UpdateAnswer)
			r.Delete("/answers/{id}", routes.DeleteAnswer)
			r.Post("/answers/sorting/{id}", routes.SortAnswers)

			// documents
			r.Post("/documents", routes.CreateDocument)
			r.With(appMiddleware.RejectDemo).Post("/documents/upload", routes.UploadDocument)
			r.Patch("/documents/{id}", routes.UpdateDocument)
			r.Delete("/documents/{id}", routes.DeleteDocument)

			// series
			r.Get("/series", routes.ListSeries)
			r.Post("/series", routes.CreateSeries)
			r.Patch("/series/{id}", routes.UpdateSeries)
			r.Delete("/series/{id}", routes.DeleteSeries)
			r.Get("/series/{id}/used_questions", routes.ListRecentQuestionUsageForSeries)

			// events
			r.Get("/events/{id}", routes.GetEvent)
			r.Post("/events", routes.CreateEvent)
			r.Patch("/events/{id}", routes.UpdateEvent)
			r.Delete("/events/{id}", routes.DeleteEvent)

			// rounds
			r.Post("/rounds", routes.CreateRound)
			r.Patch("/rounds/{id}", routes.UpdateRound)
			r.Delete("/rounds/{id}", routes.DeleteRound)
			r.Post("/rounds/sorting/{id}", routes.SortRounds)

			// question rounds
			r.Get("/question_rounds/{id}", routes.GetQuestionRoundsForEvent)
			r.Put("/question_rounds/{id}", routes.SetQuestionRounds)

			// decks and slides
			r.Get("/events/{id}/deck", routes.GetDeck)
			r.Post("/events/{id}/deck/generate", routes.GenerateDeck)
			r.Delete("/events/{id}/deck", routes.DeleteDeckSlides)
			r.Post("/slides", routes.CreateSlide)
			r.Patch("/slides/{id}", routes.UpdateSlide)
			r.Patch("/slides/{id}/layout", routes.UpdateSlideLayout)
			r.Post("/slides/{id}/move", routes.MoveSlide)
			r.Delete("/slides/{id}", routes.DeleteSlide)
		})
	})

	return r
}

func main() {
	godotenv.Load()
	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET environment variable is not set")
	}
	database.Connect()

	if err := os.MkdirAll(routes.UploadDir(), 0755); err != nil {
		log.Fatalf("Failed to create upload directory: %v", err)
	}

	billingClient, err := billing.FromEnv()
	if errors.Is(err, billing.ErrNotConfigured) {
		log.Println("Dodo is not configured; checkout and billing webhooks are disabled")
	} else if err != nil {
		log.Fatalf("Dodo configuration is invalid: %v", err)
	}

	r := setupRoutes(billingClient)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting HTTP server on :%s...", port)
	go func() {
		log.Printf("Server listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

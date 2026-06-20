package router

import (
	"net/http"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	_ "github.com/sudankdk/ledger/docs"
	"github.com/sudankdk/ledger/internal/handler"
	httpSwagger "github.com/swaggo/http-swagger"
)

type RouteHandler struct {
	LedgerHandler handler.LedgerHandler
}

func NewRouteHandler(handler *RouteHandler) http.Handler {

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Swagger route
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/ledgers", func(r chi.Router) {
			r.Post("/", handler.LedgerHandler.CreateLedger)
			r.Get("/", handler.LedgerHandler.ListLedgers)
			r.Get("/{id}", handler.LedgerHandler.GetLedgerByID)
			r.Put("/{id}", handler.LedgerHandler.UpdateLedger)
			r.Delete("/{id}", handler.LedgerHandler.DeleteLedger)
		})
	})
	return r
}

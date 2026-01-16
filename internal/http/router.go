package http

import (
	"html/template"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
)

// SetupRouter sets up the HTTP router with all routes.
func SetupRouter(handler *Handler) *chi.Mux {
	r := chi.NewRouter()

	// Static files (if any)
	workDir, _ := os.Getwd()
	filesDir := http.Dir(filepath.Join(workDir, "static"))
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(filesDir)))

	// Routes
	r.Get("/", handler.HandleIndex)
	r.Get("/jobs", handler.HandleListJobs)
	r.Get("/jobs/new", handler.HandleNewJob)
	r.Post("/jobs", handler.HandleCreateJob)
	r.Get("/jobs/{id}", handler.HandleJobDetail)
	r.Post("/jobs/{id}/config", handler.HandleUpdateConfig)
	r.Post("/jobs/{id}/generate-xliff", handler.HandleGenerateXLIFF)
	r.Get("/jobs/{id}/xliff/{kind}", handler.HandleDownloadXLIFF)
	r.Post("/jobs/{id}/mt-pretranslate", handler.HandleMTPretranslate)
	r.Post("/jobs/{id}/apply-mt-json", handler.HandleApplyMTJSON)
	r.Post("/jobs/{id}/upload-xliff", handler.HandleUploadXLIFF)
	r.Get("/jobs/{id}/translated-json", handler.HandleDownloadTranslatedJSON)

	return r
}

// LoadTemplates loads HTML templates from the templates directory.
func LoadTemplates() (*template.Template, error) {
	templates, err := template.ParseGlob("templates/*.html")
	if err != nil {
		return nil, err
	}
	return templates, nil
}

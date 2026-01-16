package http

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"jsonxlifflab/internal/jsonmodel"
	"jsonxlifflab/internal/mt"
	"jsonxlifflab/internal/storage"
	"jsonxlifflab/internal/xliff"
)

// Handler wraps dependencies for HTTP handlers.
type Handler struct {
	db           *storage.DB
	templates    *template.Template
	openAIClient *mt.OpenAIClient
}

// NewHandler creates a new handler instance.
func NewHandler(db *storage.DB, templates *template.Template) *Handler {
	return &Handler{
		db:           db,
		templates:    templates,
		openAIClient: mt.NewOpenAIClient(),
	}
}

// HandleIndex redirects to /jobs.
func (h *Handler) HandleIndex(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/jobs", http.StatusFound)
}

// HandleListJobs renders the jobs list page.
func (h *Handler) HandleListJobs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobs, err := h.db.ListJobs(ctx)
	if err != nil {
		log.Printf("Error listing jobs: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list jobs: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("Listing %d jobs", len(jobs))
	data := map[string]interface{}{
		"Jobs": jobs,
	}

	if err := h.templates.ExecuteTemplate(w, "jobs_list", data); err != nil {
		log.Printf("Error rendering jobs_list template: %v", err)
		http.Error(w, fmt.Sprintf("Failed to render template: %v", err), http.StatusInternalServerError)
		return
	}
}

// HandleNewJob renders the new job form.
func (h *Handler) HandleNewJob(w http.ResponseWriter, r *http.Request) {
	log.Printf("HandleNewJob called for %s", r.URL.Path)
	data := map[string]interface{}{
		"CommonLanguages": []string{"en", "es", "fr", "de", "it", "pt", "ru", "zh", "ja", "ko", "fi", "sv", "no", "da"},
	}

	if err := h.templates.ExecuteTemplate(w, "job_new", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, fmt.Sprintf("Failed to render template: %v", err), http.StatusInternalServerError)
		return
	}
	log.Printf("Template rendered successfully")
}

// renderNewJobWithError renders the new job form with an error message.
func (h *Handler) renderNewJobWithError(w http.ResponseWriter, errorMsg string) {
	data := map[string]interface{}{
		"CommonLanguages": []string{"en", "es", "fr", "de", "it", "pt", "ru", "zh", "ja", "ko", "fi", "sv", "no", "da"},
		"Error":           errorMsg,
	}

	w.WriteHeader(http.StatusBadRequest)
	if err := h.templates.ExecuteTemplate(w, "job_new", data); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render template: %v", err), http.StatusInternalServerError)
		return
	}
}

// HandleCreateJob creates a new job.
func (h *Handler) HandleCreateJob(w http.ResponseWriter, r *http.Request) {
	log.Printf("HandleCreateJob called for %s", r.URL.Path)
	ctx := r.Context()

	if err := r.ParseForm(); err != nil {
		log.Printf("Error parsing form: %v", err)
		h.renderNewJobWithError(w, "Failed to parse form: "+err.Error())
		return
	}

	sourceLang := r.FormValue("source_lang")
	targetLang := r.FormValue("target_lang")
	sourceJSONStr := r.FormValue("source_json")

	if sourceLang == "" || targetLang == "" || sourceJSONStr == "" {
		h.renderNewJobWithError(w, "Please fill in all required fields")
		return
	}

	// Parse and validate JSON
	var sourceJSONData interface{}
	if err := json.Unmarshal([]byte(sourceJSONStr), &sourceJSONData); err != nil {
		h.renderNewJobWithError(w, fmt.Sprintf("Invalid JSON: %v", err))
		return
	}

	sourceJSONMap, ok := sourceJSONData.(map[string]interface{})
	if !ok {
		h.renderNewJobWithError(w, "JSON must be an object (not an array or primitive value)")
		return
	}

	// Discover paths
	paths, err := jsonmodel.DiscoverPaths(sourceJSONMap)
	if err != nil {
		h.renderNewJobWithError(w, fmt.Sprintf("Failed to discover paths: %v", err))
		return
	}

	// Build initial config
	configJSON, err := json.Marshal(paths)
	if err != nil {
		h.renderNewJobWithError(w, "Failed to process configuration")
		return
	}

	sourceJSONBytes, err := json.Marshal(sourceJSONMap)
	if err != nil {
		h.renderNewJobWithError(w, "Failed to process source JSON")
		return
	}

	job, err := h.db.CreateJob(ctx, sourceLang, targetLang, sourceJSONBytes, configJSON)
	if err != nil {
		log.Printf("Error creating job: %v", err)
		h.renderNewJobWithError(w, fmt.Sprintf("Failed to create job: %v", err))
		return
	}

	log.Printf("Job created successfully with ID: %s", job.ID)
	http.Redirect(w, r, fmt.Sprintf("/jobs/%s", job.ID), http.StatusFound)
}

// HandleJobDetail renders the job detail page.
func (h *Handler) HandleJobDetail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobIDStr := chi.URLParam(r, "id")
	log.Printf("HandleJobDetail called for job ID: %s", jobIDStr)
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		log.Printf("Invalid job ID: %s, error: %v", jobIDStr, err)
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	job, err := h.db.GetJob(ctx, jobID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get job: %v", err), http.StatusInternalServerError)
		return
	}
	if job == nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	// Parse source JSON
	var sourceJSON map[string]interface{}
	if err := json.Unmarshal(job.SourceJSON, &sourceJSON); err != nil {
		http.Error(w, "Failed to parse source JSON", http.StatusInternalServerError)
		return
	}

	// Parse config
	var pathConfigs []jsonmodel.PathConfig
	if err := json.Unmarshal(job.Config, &pathConfigs); err != nil {
		http.Error(w, "Failed to parse config", http.StatusInternalServerError)
		return
	}

	// Enrich with sample values
	type PathConfigWithSample struct {
		jsonmodel.PathConfig
		SampleValue string
	}
	pathsWithSamples := make([]PathConfigWithSample, len(pathConfigs))
	for i, pc := range pathConfigs {
		pathsWithSamples[i] = PathConfigWithSample{
			PathConfig:  pc,
			SampleValue: jsonmodel.GetSampleValue(sourceJSON, pc.Path),
		}
	}

	// Check for XLIFF files
	sourceXLIFF, _ := h.db.GetXLIFFFile(ctx, jobID, "source")
	mtXLIFF, _ := h.db.GetXLIFFFile(ctx, jobID, "mt_pretranslated")
	humanXLIFF, _ := h.db.GetXLIFFFile(ctx, jobID, "human_final")

	data := map[string]interface{}{
		"Job":          job,
		"Paths":        pathsWithSamples,
		"SourceXLIFF":  sourceXLIFF,
		"MTXLIFF":      mtXLIFF,
		"HumanXLIFF":   humanXLIFF,
		"HasTranslatedJSON": job.TranslatedJSON != nil && len(job.TranslatedJSON) > 0,
	}

	if err := h.templates.ExecuteTemplate(w, "job_detail", data); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render template: %v", err), http.StatusInternalServerError)
		return
	}
}

// HandleUpdateConfig updates the job config.
func (h *Handler) HandleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobIDStr := chi.URLParam(r, "id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	job, err := h.db.GetJob(ctx, jobID)
	if err != nil || job == nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	// Parse existing config
	var pathConfigs []jsonmodel.PathConfig
	if err := json.Unmarshal(job.Config, &pathConfigs); err != nil {
		http.Error(w, "Failed to parse config", http.StatusInternalServerError)
		return
	}

	// Update from form
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	configMap := make(map[string]*jsonmodel.PathConfig)
	for i := range pathConfigs {
		configMap[pathConfigs[i].Path] = &pathConfigs[i]
	}

	// Update translate flags and tags
	for path, pc := range configMap {
		translateKey := fmt.Sprintf("translate_%s", path)
		pc.Translate = r.FormValue(translateKey) == "on"
		tagKey := fmt.Sprintf("tag_%s", path)
		pc.Tag = r.FormValue(tagKey)
	}

	// Convert back to slice
	updatedConfigs := make([]jsonmodel.PathConfig, 0, len(configMap))
	for _, pc := range configMap {
		updatedConfigs = append(updatedConfigs, *pc)
	}

	configJSON, err := json.Marshal(updatedConfigs)
	if err != nil {
		http.Error(w, "Failed to marshal config", http.StatusInternalServerError)
		return
	}

	if err := h.db.UpdateJobConfig(ctx, jobID, configJSON); err != nil {
		http.Error(w, fmt.Sprintf("Failed to update config: %v", err), http.StatusInternalServerError)
		return
	}

	// Return htmx fragment
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<div class="alert alert-success">Config saved!</div>`)
}

// HandleGenerateXLIFF generates source XLIFF.
func (h *Handler) HandleGenerateXLIFF(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobIDStr := chi.URLParam(r, "id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	job, err := h.db.GetJob(ctx, jobID)
	if err != nil || job == nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	// Parse source JSON and config
	var sourceJSON map[string]interface{}
	if err := json.Unmarshal(job.SourceJSON, &sourceJSON); err != nil {
		http.Error(w, "Failed to parse source JSON", http.StatusInternalServerError)
		return
	}

	var pathConfigs []jsonmodel.PathConfig
	if err := json.Unmarshal(job.Config, &pathConfigs); err != nil {
		http.Error(w, "Failed to parse config", http.StatusInternalServerError)
		return
	}

	// Generate XLIFF
	xliffContent, err := xliff.GenerateSourceXLIFF(jobID.String(), job.SourceLang, job.TargetLang, sourceJSON, pathConfigs)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to generate XLIFF: %v", err), http.StatusInternalServerError)
		return
	}

	// Save XLIFF
	if _, err := h.db.SaveXLIFFFile(ctx, jobID, "source", xliffContent); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save XLIFF: %v", err), http.StatusInternalServerError)
		return
	}

	// Update status
	if err := h.db.UpdateJobStatus(ctx, jobID, "xliff_generated"); err != nil {
		log.Printf("Failed to update status: %v", err)
	}

	http.Redirect(w, r, fmt.Sprintf("/jobs/%s", jobID), http.StatusFound)
}

// HandleDownloadXLIFF serves an XLIFF file for download.
func (h *Handler) HandleDownloadXLIFF(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobIDStr := chi.URLParam(r, "id")
	kind := chi.URLParam(r, "kind")

	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	xliffFile, err := h.db.GetXLIFFFile(ctx, jobID, kind)
	if err != nil || xliffFile == nil {
		http.Error(w, "XLIFF file not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/xml")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=job-%s-%s.xliff", jobIDStr, kind))
	w.Write([]byte(xliffFile.Content))
}

// HandleMTPretranslate performs MT pre-translation.
func (h *Handler) HandleMTPretranslate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobIDStr := chi.URLParam(r, "id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	job, err := h.db.GetJob(ctx, jobID)
	if err != nil || job == nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	// Get source XLIFF (we'll use source JSON and config to build segments instead)
	sourceXLIFF, err := h.db.GetXLIFFFile(ctx, jobID, "source")
	if err != nil || sourceXLIFF == nil {
		http.Error(w, "Source XLIFF not found. Generate it first.", http.StatusBadRequest)
		return
	}

	// Parse source JSON and config to build segments
	var sourceJSON map[string]interface{}
	if err := json.Unmarshal(job.SourceJSON, &sourceJSON); err != nil {
		http.Error(w, "Failed to parse source JSON", http.StatusInternalServerError)
		return
	}

	var pathConfigs []jsonmodel.PathConfig
	if err := json.Unmarshal(job.Config, &pathConfigs); err != nil {
		http.Error(w, "Failed to parse config", http.StatusInternalServerError)
		return
	}

	// Build segments for translatable paths
	var segments []mt.Segment
	for _, pc := range pathConfigs {
		if !pc.Translate {
			continue
		}
		val, err := jsonmodel.GetByPath(sourceJSON, pc.Path)
		if err != nil {
			continue
		}
		sourceText := fmt.Sprintf("%v", val)
		if str, ok := val.(string); ok {
			sourceText = str
		}
		segments = append(segments, mt.Segment{
			ID:     pc.Path,
			Source: sourceText,
		})
	}

	// Translate
	results, err := mt.TranslateSegments(ctx, h.openAIClient, job.SourceLang, job.TargetLang, segments)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to translate: %v", err), http.StatusInternalServerError)
		return
	}

	// Build translations map
	translations := make(map[string]string)
	for _, result := range results {
		translations[result.ID] = result.Target
	}

	// Add targets to source XLIFF
	mtXLIFFContent, err := xliff.AddTargetsToXLIFF(sourceXLIFF.Content, translations)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to add targets: %v", err), http.StatusInternalServerError)
		return
	}

	// Save MT XLIFF
	if _, err := h.db.SaveXLIFFFile(ctx, jobID, "mt_pretranslated", mtXLIFFContent); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save MT XLIFF: %v", err), http.StatusInternalServerError)
		return
	}

	// Update status
	if err := h.db.UpdateJobStatus(ctx, jobID, "mt_pretranslated"); err != nil {
		log.Printf("Failed to update status: %v", err)
	}

	http.Redirect(w, r, fmt.Sprintf("/jobs/%s", jobID), http.StatusFound)
}

// HandleApplyMTJSON applies MT translations to JSON.
func (h *Handler) HandleApplyMTJSON(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobIDStr := chi.URLParam(r, "id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	job, err := h.db.GetJob(ctx, jobID)
	if err != nil || job == nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	// Get MT XLIFF
	mtXLIFF, err := h.db.GetXLIFFFile(ctx, jobID, "mt_pretranslated")
	if err != nil || mtXLIFF == nil {
		http.Error(w, "MT XLIFF not found", http.StatusNotFound)
		return
	}

	// Parse XLIFF to get translations
	translations, err := xliff.ParseXLIFF(mtXLIFF.Content)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse XLIFF: %v", err), http.StatusInternalServerError)
		return
	}

	// Parse source JSON
	var sourceJSON map[string]interface{}
	if err := json.Unmarshal(job.SourceJSON, &sourceJSON); err != nil {
		http.Error(w, "Failed to parse source JSON", http.StatusInternalServerError)
		return
	}

	// Create a deep copy for translated JSON
	translatedJSONBytes, _ := json.Marshal(sourceJSON)
	var translatedJSON map[string]interface{}
	if err := json.Unmarshal(translatedJSONBytes, &translatedJSON); err != nil {
		http.Error(w, "Failed to copy source JSON", http.StatusInternalServerError)
		return
	}

	// Apply translations
	for path, targetText := range translations {
		if err := jsonmodel.SetByPath(translatedJSON, path, targetText); err != nil {
			log.Printf("Warning: failed to set path %s: %v", path, err)
		}
	}

	// Save translated JSON
	translatedJSONBytes, err = json.Marshal(translatedJSON)
	if err != nil {
		http.Error(w, "Failed to marshal translated JSON", http.StatusInternalServerError)
		return
	}

	if err := h.db.UpdateJobTranslatedJSON(ctx, jobID, translatedJSONBytes); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save translated JSON: %v", err), http.StatusInternalServerError)
		return
	}

	// Update status
	if err := h.db.UpdateJobStatus(ctx, jobID, "translated"); err != nil {
		log.Printf("Failed to update status: %v", err)
	}

	http.Redirect(w, r, fmt.Sprintf("/jobs/%s", jobID), http.StatusFound)
}

// HandleUploadXLIFF handles uploaded translated XLIFF.
func (h *Handler) HandleUploadXLIFF(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobIDStr := chi.URLParam(r, "id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	job, err := h.db.GetJob(ctx, jobID)
	if err != nil || job == nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB max
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("xliff_file")
	if err != nil {
		http.Error(w, "Failed to get uploaded file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read file content
	xliffContent := make([]byte, header.Size)
	if _, err := file.Read(xliffContent); err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	// Get source XLIFF to validate structure
	sourceXLIFF, err := h.db.GetXLIFFFile(ctx, jobID, "source")
	if err != nil || sourceXLIFF == nil {
		http.Error(w, "Source XLIFF not found. Cannot validate uploaded XLIFF.", http.StatusBadRequest)
		return
	}

	// Parse config to get expected paths for validation
	var pathConfigs []jsonmodel.PathConfig
	if err := json.Unmarshal(job.Config, &pathConfigs); err != nil {
		http.Error(w, "Failed to parse config", http.StatusInternalServerError)
		return
	}

	expectedUnitIDs := make([]string, 0)
	for _, pc := range pathConfigs {
		if pc.Translate {
			expectedUnitIDs = append(expectedUnitIDs, pc.Path)
		}
	}

	// Validate uploaded XLIFF
	if err := xliff.ValidateXLIFFStructure(string(xliffContent), expectedUnitIDs); err != nil {
		http.Error(w, fmt.Sprintf("Invalid XLIFF structure: %v", err), http.StatusBadRequest)
		return
	}

	// Parse translations
	translations, err := xliff.ParseXLIFF(string(xliffContent))
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse XLIFF: %v", err), http.StatusInternalServerError)
		return
	}

	// Parse source JSON
	var sourceJSON map[string]interface{}
	if err := json.Unmarshal(job.SourceJSON, &sourceJSON); err != nil {
		http.Error(w, "Failed to parse source JSON", http.StatusInternalServerError)
		return
	}

	// Create translated JSON
	translatedJSONBytes, _ := json.Marshal(sourceJSON)
	var translatedJSON map[string]interface{}
	if err := json.Unmarshal(translatedJSONBytes, &translatedJSON); err != nil {
		http.Error(w, "Failed to copy source JSON", http.StatusInternalServerError)
		return
	}

	// Apply translations
	for path, targetText := range translations {
		if err := jsonmodel.SetByPath(translatedJSON, path, targetText); err != nil {
			log.Printf("Warning: failed to set path %s: %v", path, err)
		}
	}

	// Save translated JSON
	translatedJSONBytes, err = json.Marshal(translatedJSON)
	if err != nil {
		http.Error(w, "Failed to marshal translated JSON", http.StatusInternalServerError)
		return
	}

	if err := h.db.UpdateJobTranslatedJSON(ctx, jobID, translatedJSONBytes); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save translated JSON: %v", err), http.StatusInternalServerError)
		return
	}

	// Save uploaded XLIFF
	if _, err := h.db.SaveXLIFFFile(ctx, jobID, "human_final", string(xliffContent)); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save XLIFF: %v", err), http.StatusInternalServerError)
		return
	}

	// Update status
	if err := h.db.UpdateJobStatus(ctx, jobID, "translated"); err != nil {
		log.Printf("Failed to update status: %v", err)
	}

	http.Redirect(w, r, fmt.Sprintf("/jobs/%s", jobID), http.StatusFound)
}

// HandleDownloadTranslatedJSON serves the translated JSON.
func (h *Handler) HandleDownloadTranslatedJSON(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jobIDStr := chi.URLParam(r, "id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	job, err := h.db.GetJob(ctx, jobID)
	if err != nil || job == nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	if job.TranslatedJSON == nil || len(job.TranslatedJSON) == 0 {
		http.Error(w, "Translated JSON not available", http.StatusNotFound)
		return
	}

	// Pretty print JSON
	var jsonData interface{}
	if err := json.Unmarshal(job.TranslatedJSON, &jsonData); err != nil {
		http.Error(w, "Failed to parse translated JSON", http.StatusInternalServerError)
		return
	}

	prettyJSON, err := json.MarshalIndent(jsonData, "", "  ")
	if err != nil {
		http.Error(w, "Failed to format JSON", http.StatusInternalServerError)
		return
	}

	download := r.URL.Query().Get("download")
	if download == "1" {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=job-%s-translated.json", jobIDStr))
	} else {
		w.Header().Set("Content-Type", "application/json")
	}

	w.Write(prettyJSON)
}

package patient

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/medblocks/fhir-facade/internal/fhirutil"
	"github.com/samply/golang-fhir-models/fhir-models/fhir"
	"go.uber.org/zap"
)

type Handler struct {
	service Service
	logger  *zap.Logger
	baseURL string
}

func NewHandler(service Service, logger *zap.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
		baseURL: "http://localhost:8080/fhir",
	}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	patients := r.Group("/Patient")
	{
		patients.GET("/:id", h.Read)
		patients.GET("", h.Search)
		patients.POST("", h.Create)
		patients.PUT("/:id", h.Update)
		patients.DELETE("/:id", h.Delete)
	}
}

// Read godoc
// @Summary Read a Patient resource
// @Description Get a Patient by ID
// @Tags Patient
// @Accept json
// @Produce json
// @Param id path int true "Patient ID"
// @Success 200 {object} fhir.Patient
// @Failure 404 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Patient/{id} [get]
func (h *Handler) Read(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fhirutil.SendBadRequest(c, "Invalid patient ID")
		return
	}

	patient, err := h.service.Get(c.Request.Context(), int32(id))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			fhirutil.SendNotFound(c, "Patient", idStr)
			return
		}
		h.logger.Error("Failed to get patient", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to retrieve patient")
		return
	}

	c.JSON(http.StatusOK, patient)
}

// Search godoc
// @Summary Search Patient resources
// @Description Search for Patients with optional filters
// @Tags Patient
// @Accept json
// @Produce json
// @Param _id query int false "Patient ID"
// @Param identifier query string false "Patient identifier"
// @Param name query string false "Patient name (first or last)"
// @Param gender query string false "Patient gender"
// @Param birthdate query string false "Patient birth date (YYYY-MM-DD)"
// @Param _count query int false "Number of results (default 100)"
// @Param _offset query int false "Offset for pagination (default 0)"
// @Success 200 {object} fhir.Bundle
// @Failure 400 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Patient [get]
func (h *Handler) Search(c *gin.Context) {
	params := SearchParams{
		Limit:  100,
		Offset: 0,
	}

	if idStr := c.Query("_id"); idStr != "" {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			fhirutil.SendBadRequest(c, "Invalid _id parameter")
			return
		}
		patient, err := h.service.Get(c.Request.Context(), int32(id))
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				bundle := fhirutil.NewSearchBundle(h.baseURL, 0).Build()
				c.JSON(http.StatusOK, bundle)
				return
			}
			h.logger.Error("Failed to get patient", zap.Error(err))
			fhirutil.SendInternalError(c, "Failed to search patients")
			return
		}
		bundle := fhirutil.NewSearchBundle(h.baseURL, 1)
		_ = bundle.AddEntry("Patient", *patient.Id, patient)
		c.JSON(http.StatusOK, bundle.Build())
		return
	}

	if identifier := c.Query("identifier"); identifier != "" {
		params.Identifier = &identifier
	}
	if name := c.Query("name"); name != "" {
		params.Name = &name
	}
	if gender := c.Query("gender"); gender != "" {
		params.Gender = &gender
	}
	if birthdate := c.Query("birthdate"); birthdate != "" {
		t, err := time.Parse("2006-01-02", birthdate)
		if err != nil {
			fhirutil.SendBadRequest(c, "Invalid birthdate format. Use YYYY-MM-DD")
			return
		}
		params.BirthDate = &t
	}
	if countStr := c.Query("_count"); countStr != "" {
		count, err := strconv.Atoi(countStr)
		if err != nil || count < 0 {
			fhirutil.SendBadRequest(c, "Invalid _count parameter")
			return
		}
		params.Limit = int32(count)
	}
	if offsetStr := c.Query("_offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			fhirutil.SendBadRequest(c, "Invalid _offset parameter")
			return
		}
		params.Offset = int32(offset)
	}

	patients, total, err := h.service.Search(c.Request.Context(), params)
	if err != nil {
		h.logger.Error("Failed to search patients", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to search patients")
		return
	}

	bundle := fhirutil.NewSearchBundle(h.baseURL, int(total))
	for _, p := range patients {
		_ = bundle.AddEntry("Patient", *p.Id, p)
	}

	c.JSON(http.StatusOK, bundle.Build())
}

// Create godoc
// @Summary Create a Patient resource
// @Description Create a new Patient
// @Tags Patient
// @Accept json
// @Produce json
// @Param patient body fhir.Patient true "Patient resource"
// @Success 201 {object} fhir.Patient
// @Failure 400 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Patient [post]
func (h *Handler) Create(c *gin.Context) {
	var patient fhir.Patient
	if err := c.ShouldBindJSON(&patient); err != nil {
		fhirutil.SendBadRequest(c, "Invalid Patient resource: "+err.Error())
		return
	}

	if len(patient.Name) == 0 || patient.Name[0].Family == nil || len(patient.Name[0].Given) == 0 {
		fhirutil.SendBadRequest(c, "Patient must have at least one name with family and given")
		return
	}

	created, err := h.service.Create(c.Request.Context(), patient)
	if err != nil {
		h.logger.Error("Failed to create patient", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to create patient")
		return
	}

	c.Header("Location", h.baseURL+"/Patient/"+*created.Id)
	c.JSON(http.StatusCreated, created)
}

// Update godoc
// @Summary Update a Patient resource
// @Description Update an existing Patient by ID
// @Tags Patient
// @Accept json
// @Produce json
// @Param id path int true "Patient ID"
// @Param patient body fhir.Patient true "Patient resource"
// @Success 200 {object} fhir.Patient
// @Failure 400 {object} fhir.OperationOutcome
// @Failure 404 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Patient/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fhirutil.SendBadRequest(c, "Invalid patient ID")
		return
	}

	var patient fhir.Patient
	if err := c.ShouldBindJSON(&patient); err != nil {
		fhirutil.SendBadRequest(c, "Invalid Patient resource: "+err.Error())
		return
	}

	if len(patient.Name) == 0 || patient.Name[0].Family == nil || len(patient.Name[0].Given) == 0 {
		fhirutil.SendBadRequest(c, "Patient must have at least one name with family and given")
		return
	}

	updated, err := h.service.Update(c.Request.Context(), int32(id), patient)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			fhirutil.SendNotFound(c, "Patient", idStr)
			return
		}
		h.logger.Error("Failed to update patient", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to update patient")
		return
	}

	c.JSON(http.StatusOK, updated)
}

// Delete godoc
// @Summary Delete a Patient resource
// @Description Delete a Patient by ID
// @Tags Patient
// @Accept json
// @Produce json
// @Param id path int true "Patient ID"
// @Success 204 "No Content"
// @Failure 404 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Patient/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fhirutil.SendBadRequest(c, "Invalid patient ID")
		return
	}

	if err := h.service.Delete(c.Request.Context(), int32(id)); err != nil {
		if errors.Is(err, ErrNotFound) {
			fhirutil.SendNotFound(c, "Patient", idStr)
			return
		}
		h.logger.Error("Failed to delete patient", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to delete patient")
		return
	}

	c.Status(http.StatusNoContent)
}

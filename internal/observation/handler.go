package observation

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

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
	observations := r.Group("/Observation")
	{
		observations.GET("/:id", h.Read)
		observations.GET("", h.Search)
		observations.POST("", h.Create)
		observations.PUT("/:id", h.Update)
		observations.DELETE("/:id", h.Delete)
	}
}

// Read godoc
// @Summary Read an Observation resource
// @Description Get an Observation by ID (format: bp-{id} or hr-{id})
// @Tags Observation
// @Accept json
// @Produce json
// @Param id path string true "Observation ID (bp-1 for blood pressure, hr-1 for heart rate)"
// @Success 200 {object} fhir.Observation
// @Failure 404 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Observation/{id} [get]
func (h *Handler) Read(c *gin.Context) {
	id := c.Param("id")

	obs, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			fhirutil.SendNotFound(c, "Observation", id)
			return
		}
		if strings.Contains(err.Error(), "invalid observation") || strings.Contains(err.Error(), "unknown observation") {
			fhirutil.SendBadRequest(c, err.Error())
			return
		}
		h.logger.Error("Failed to get observation", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to retrieve observation")
		return
	}

	c.JSON(http.StatusOK, obs)
}

// Search godoc
// @Summary Search Observation resources
// @Description Search for Observations with optional filters
// @Tags Observation
// @Accept json
// @Produce json
// @Param _id query string false "Observation ID"
// @Param patient query string false "Patient reference (Patient/{id})"
// @Param code query string false "LOINC code (85354-9 for BP, 8867-4 for HR)"
// @Param date query string false "Observation date (YYYY-MM-DD)"
// @Param _count query int false "Number of results (default 100)"
// @Param _offset query int false "Offset for pagination (default 0)"
// @Success 200 {object} fhir.Bundle
// @Failure 400 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Observation [get]
func (h *Handler) Search(c *gin.Context) {
	params := ServiceSearchParams{
		Limit:  100,
		Offset: 0,
	}

	if idStr := c.Query("_id"); idStr != "" {
		obs, err := h.service.Get(c.Request.Context(), idStr)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				bundle := fhirutil.NewSearchBundle(h.baseURL, 0).Build()
				c.JSON(http.StatusOK, bundle)
				return
			}
			if strings.Contains(err.Error(), "invalid observation") || strings.Contains(err.Error(), "unknown observation") {
				fhirutil.SendBadRequest(c, err.Error())
				return
			}
			h.logger.Error("Failed to get observation", zap.Error(err))
			fhirutil.SendInternalError(c, "Failed to search observations")
			return
		}
		bundle := fhirutil.NewSearchBundle(h.baseURL, 1)
		_ = bundle.AddEntry("Observation", *obs.Id, obs)
		c.JSON(http.StatusOK, bundle.Build())
		return
	}

	if patient := c.Query("patient"); patient != "" {
		patientRef := patient
		if strings.HasPrefix(patientRef, "Patient/") {
			idStr := strings.TrimPrefix(patientRef, "Patient/")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fhirutil.SendBadRequest(c, "Invalid patient reference")
				return
			}
			patientID := int32(id)
			params.PatientID = &patientID
		} else {
			id, err := strconv.Atoi(patientRef)
			if err != nil {
				fhirutil.SendBadRequest(c, "Invalid patient reference. Use Patient/{id} or just {id}")
				return
			}
			patientID := int32(id)
			params.PatientID = &patientID
		}
	}

	if code := c.Query("code"); code != "" {
		params.Code = &code
	}

	if date := c.Query("date"); date != "" {
		params.Date = &date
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

	observations, total, err := h.service.Search(c.Request.Context(), params)
	if err != nil {
		h.logger.Error("Failed to search observations", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to search observations")
		return
	}

	bundle := fhirutil.NewSearchBundle(h.baseURL, int(total))
	for _, obs := range observations {
		_ = bundle.AddEntry("Observation", *obs.Id, obs)
	}

	c.JSON(http.StatusOK, bundle.Build())
}

// Create godoc
// @Summary Create an Observation resource
// @Description Create a new Observation (blood pressure or heart rate based on LOINC code)
// @Tags Observation
// @Accept json
// @Produce json
// @Param observation body fhir.Observation true "Observation resource"
// @Success 201 {object} fhir.Observation
// @Failure 400 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Observation [post]
func (h *Handler) Create(c *gin.Context) {
	var obs fhir.Observation
	if err := c.ShouldBindJSON(&obs); err != nil {
		fhirutil.SendBadRequest(c, "Invalid Observation resource: "+err.Error())
		return
	}

	if len(obs.Code.Coding) == 0 {
		fhirutil.SendBadRequest(c, "Observation must have at least one code.coding")
		return
	}

	created, err := h.service.Create(c.Request.Context(), obs)
	if err != nil {
		if strings.Contains(err.Error(), "unsupported observation") {
			fhirutil.SendBadRequest(c, err.Error()+". Supported codes: 85354-9 (Blood Pressure), 8867-4 (Heart Rate)")
			return
		}
		h.logger.Error("Failed to create observation", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to create observation")
		return
	}

	c.Header("Location", h.baseURL+"/Observation/"+*created.Id)
	c.JSON(http.StatusCreated, created)
}

// Update godoc
// @Summary Update an Observation resource
// @Description Update an existing Observation by ID
// @Tags Observation
// @Accept json
// @Produce json
// @Param id path string true "Observation ID"
// @Param observation body fhir.Observation true "Observation resource"
// @Success 200 {object} fhir.Observation
// @Failure 400 {object} fhir.OperationOutcome
// @Failure 404 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Observation/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")

	var obs fhir.Observation
	if err := c.ShouldBindJSON(&obs); err != nil {
		fhirutil.SendBadRequest(c, "Invalid Observation resource: "+err.Error())
		return
	}

	if len(obs.Code.Coding) == 0 {
		fhirutil.SendBadRequest(c, "Observation must have at least one code.coding")
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, obs)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			fhirutil.SendNotFound(c, "Observation", id)
			return
		}
		if strings.Contains(err.Error(), "mismatch") || strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "unsupported") {
			fhirutil.SendBadRequest(c, err.Error())
			return
		}
		h.logger.Error("Failed to update observation", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to update observation")
		return
	}

	c.JSON(http.StatusOK, updated)
}

// Delete godoc
// @Summary Delete an Observation resource
// @Description Delete an Observation by ID
// @Tags Observation
// @Accept json
// @Produce json
// @Param id path string true "Observation ID"
// @Success 204 "No Content"
// @Failure 404 {object} fhir.OperationOutcome
// @Failure 500 {object} fhir.OperationOutcome
// @Router /fhir/Observation/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			fhirutil.SendNotFound(c, "Observation", id)
			return
		}
		if strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "unknown") {
			fhirutil.SendBadRequest(c, err.Error())
			return
		}
		h.logger.Error("Failed to delete observation", zap.Error(err))
		fhirutil.SendInternalError(c, "Failed to delete observation")
		return
	}

	c.Status(http.StatusNoContent)
}

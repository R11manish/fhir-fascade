package fhirutil

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/samply/golang-fhir-models/fhir-models/fhir"
)

func ptr[T any](v T) *T {
	return &v
}

func NewOperationOutcome(severity fhir.IssueSeverity, issueType fhir.IssueType, diagnostics string) fhir.OperationOutcome {
	return fhir.OperationOutcome{
		Issue: []fhir.OperationOutcomeIssue{
			{
				Severity:    severity,
				Code:        issueType,
				Diagnostics: ptr(diagnostics),
			},
		},
	}
}

func SendOperationOutcome(c *gin.Context, statusCode int, severity fhir.IssueSeverity, issueType fhir.IssueType, diagnostics string) {
	outcome := NewOperationOutcome(severity, issueType, diagnostics)
	c.Header("Content-Type", "application/fhir+json")
	c.JSON(statusCode, outcome)
}

func SendNotFound(c *gin.Context, resourceType, id string) {
	SendOperationOutcome(c, http.StatusNotFound, fhir.IssueSeverityError, fhir.IssueTypeNotFound,
		resourceType+" with ID "+id+" not found")
}

func SendBadRequest(c *gin.Context, message string) {
	SendOperationOutcome(c, http.StatusBadRequest, fhir.IssueSeverityError, fhir.IssueTypeInvalid, message)
}

func SendInternalError(c *gin.Context, message string) {
	SendOperationOutcome(c, http.StatusInternalServerError, fhir.IssueSeverityError, fhir.IssueTypeException, message)
}

func SendMethodNotAllowed(c *gin.Context, message string) {
	SendOperationOutcome(c, http.StatusMethodNotAllowed, fhir.IssueSeverityError, fhir.IssueTypeNotSupported, message)
}

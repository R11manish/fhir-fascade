package fhirutil

import (
	"strings"

	"github.com/gin-gonic/gin"
)

func FHIRContentType() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "application/fhir+json")
		c.Next()
	}
}

func ValidateFHIRRequest() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "POST" || c.Request.Method == "PUT" {
			contentType := c.GetHeader("Content-Type")
			if contentType != "" &&
				!strings.Contains(contentType, "application/fhir+json") &&
				!strings.Contains(contentType, "application/json") {
				SendBadRequest(c, "Content-Type must be application/fhir+json or application/json")
				c.Abort()
				return
			}
		}

		accept := c.GetHeader("Accept")
		if accept != "" && accept != "*/*" &&
			!strings.Contains(accept, "application/fhir+json") &&
			!strings.Contains(accept, "application/json") {
			SendBadRequest(c, "Accept header must include application/fhir+json or application/json")
			c.Abort()
			return
		}

		c.Next()
	}
}

package fhirutil

import (
	"encoding/json"
	"fmt"

	"github.com/samply/golang-fhir-models/fhir-models/fhir"
)

type BundleBuilder struct {
	bundleType fhir.BundleType
	total      int
	baseURL    string
	entries    []fhir.BundleEntry
}

func NewSearchBundle(baseURL string, total int) *BundleBuilder {
	return &BundleBuilder{
		bundleType: fhir.BundleTypeSearchset,
		total:      total,
		baseURL:    baseURL,
		entries:    make([]fhir.BundleEntry, 0),
	}
}

func (b *BundleBuilder) AddEntry(resourceType string, id string, resource interface{}) error {
	resourceJSON, err := json.Marshal(resource)
	if err != nil {
		return fmt.Errorf("failed to marshal resource: %w", err)
	}

	fullURL := fmt.Sprintf("%s/%s/%s", b.baseURL, resourceType, id)

	entry := fhir.BundleEntry{
		FullUrl:  ptr(fullURL),
		Resource: resourceJSON,
		Search: &fhir.BundleEntrySearch{
			Mode: ptr(fhir.SearchEntryModeMatch),
		},
	}

	b.entries = append(b.entries, entry)
	return nil
}

func (b *BundleBuilder) Build() fhir.Bundle {
	total := b.total
	return fhir.Bundle{
		Type:  b.bundleType,
		Total: &total,
		Entry: b.entries,
	}
}

func NewTransactionResponseBundle() *BundleBuilder {
	return &BundleBuilder{
		bundleType: fhir.BundleTypeTransactionResponse,
		entries:    make([]fhir.BundleEntry, 0),
	}
}

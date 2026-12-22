package api

import (
	"net/http"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestMarketplacePhotoAndConflictContract(t *testing.T) {
	t.Parallel()

	doc, err := openapi3.NewLoader().LoadFromData(OpenAPIYAML())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"PhotoUploadForm", "ListingWriteRequest", "Listing"} {
		schema := doc.Components.Schemas[name]
		if schema == nil || schema.Value == nil {
			t.Fatalf("missing schema %s", name)
		}
		field := schema.Value.Properties["publicUrl"]
		if name != "PhotoUploadForm" {
			photos := schema.Value.Properties["photoUrls"]
			if photos == nil || photos.Value == nil {
				t.Fatalf("missing %s.photoUrls", name)
			}
			field = photos.Value.Items
		}
		if field == nil || field.Value == nil || field.Value.Format != "uri-reference" {
			t.Errorf("%s must support relative photo URLs", name)
		}
	}

	for _, suffix := range []string{"favorite", "views", "messages"} {
		path := doc.Paths.Find("/api/v1/listings/{listing_id}/" + suffix)
		if path == nil {
			t.Fatalf("missing path for %s", suffix)
		}
		op := path.Post
		if suffix == "favorite" {
			op = path.Put
		}
		if op == nil || op.Responses == nil || op.Responses.Status(http.StatusConflict) == nil {
			t.Errorf("%s must document HTTP 409", suffix)
		}
	}
}

package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"elect-tn-backend/internal/api"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"
)

// validateRequestBody runs the generated OpenAPI request validator against a
// body, exactly like the HTTP middleware does before a handler is reached.
func validateRequestBody(t *testing.T, method, path, body string) error {
	t.Helper()

	swagger, err := api.GetSwagger()
	if err != nil {
		t.Fatalf("load swagger: %v", err)
	}
	router, err := legacy.NewRouter(swagger)
	if err != nil {
		t.Fatalf("build router: %v", err)
	}

	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	route, pathParams, err := router.FindRoute(request)
	if err != nil {
		t.Fatalf("find route %s %s: %v", method, path, err)
	}

	return openapi3filter.ValidateRequest(context.Background(), &openapi3filter.RequestValidationInput{
		Request:    request,
		PathParams: pathParams,
		Route:      route,
		Options: &openapi3filter.Options{
			AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		},
	})
}

// The admin form omits the dates when nothing is scheduled: the creation
// schemas must accept a body without them.
func TestCreateAcceptsOmittedSchedule(t *testing.T) {
	for _, path := range []string{"/elections", "/election-groups"} {
		if err := validateRequestBody(t, http.MethodPost, path, `{"title":"x"}`); err != nil {
			t.Fatalf("%s without dates must be accepted: %v", path, err)
		}
	}
}

// An explicit null is the "clear it" signal on PUT, not a way to skip a date
// on creation. Pinning both sides keeps the frontend contract honest.
func TestScheduleNullIsAcceptedOnUpdateOnly(t *testing.T) {
	for _, path := range []string{"/elections", "/election-groups"} {
		if err := validateRequestBody(t, http.MethodPost, path, `{"title":"x","opens_at":null}`); err == nil {
			t.Fatalf("%s must reject a null opening date", path)
		}
		if err := validateRequestBody(t, http.MethodPost, path, `{"title":"x","candidacy_opens_at":null}`); err == nil {
			t.Fatalf("%s must reject a null candidacy start date", path)
		}
	}

	err := validateRequestBody(
		t,
		http.MethodPut,
		"/elections/00000000-0000-0000-0000-000000000000",
		`{"opens_at":null,"closes_at":null,"candidacy_opens_at":null}`,
	)
	if err != nil {
		t.Fatalf("PUT must accept null dates to clear them: %v", err)
	}
}

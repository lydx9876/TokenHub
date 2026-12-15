package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func newAPIKeyFilterTestServer(t *testing.T) (*GormStore, http.Handler, string) {
	t.Helper()
	config := ConfigFromEnv()
	config.AdminToken = "dev_admin_token"
	config.BootstrapAdminPassword = "api-key-filter-password"
	store := NewMemoryStoreWithConfig(config)
	if err := BootstrapBaseDataWithConfig(store, config); err != nil {
		t.Fatal(err)
	}
	server := NewWithConfig(store, config)
	t.Cleanup(func() { _ = server.Shutdown(context.Background()) })
	app := server.Handler()
	adminToken, _ := loginMethodRoutingAdmin(t, app, config.BootstrapAdminPassword)
	return store, app, adminToken
}

func TestAdminAPIKeysStatusFilterAndPagination(t *testing.T) {
	store, app, adminToken := newAPIKeyFilterTestServer(t)
	created := map[string]string{}
	for index, spec := range []struct {
		name   string
		status string
	}{
		{"Alpha Key", StatusActive},
		{"Beta Key", StatusActive},
		{"Gamma Key", StatusActive},
		{"Delta Off", StatusDisabled},
		{"Epsilon Off", StatusDisabled},
	} {
		key, _, err := store.CreateAPIKey(defaultProjectID, APIKey{Name: spec.name, Status: spec.status}, "thk_filter_"+string(rune('a'+index)))
		if err != nil {
			t.Fatal(err)
		}
		created[spec.name] = key.ID
	}

	firstPage := doJSON(t, app, http.MethodGet, "/api/admin/api-keys?status=active&page=1&page_size=2", nil, adminToken)
	if firstPage.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", firstPage.Code, firstPage.Body)
	}
	var payload struct {
		Data       []APIKey         `json:"data"`
		Pagination APIKeyPagination `json:"pagination"`
	}
	if err := json.Unmarshal([]byte(firstPage.Body), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Data) != 2 {
		t.Fatalf("expected 2 keys on the first page, got %d", len(payload.Data))
	}
	if payload.Pagination.Total != 3 || payload.Pagination.TotalPages != 2 || payload.Pagination.Page != 1 || payload.Pagination.PageSize != 2 {
		t.Fatalf("unexpected pagination metadata: %+v", payload.Pagination)
	}
	for _, key := range payload.Data {
		if key.Status != StatusActive {
			t.Fatalf("status filter leaked %q", key.Status)
		}
	}

	secondPage := doJSON(t, app, http.MethodGet, "/api/admin/api-keys?status=active&page=2&page_size=2", nil, adminToken)
	var secondPayload struct {
		Data []APIKey `json:"data"`
	}
	if err := json.Unmarshal([]byte(secondPage.Body), &secondPayload); err != nil {
		t.Fatal(err)
	}
	if len(secondPayload.Data) != 1 {
		t.Fatalf("expected 1 key on the second page, got %d", len(secondPayload.Data))
	}
	for _, key := range secondPayload.Data {
		if key.ID == payload.Data[0].ID || key.ID == payload.Data[1].ID {
			t.Fatalf("pages must be disjoint, got duplicate %q", key.ID)
		}
	}

	disabled := doJSON(t, app, http.MethodGet, "/api/admin/api-keys?status=disabled&page_size=20", nil, adminToken)
	var disabledPayload struct {
		Data []APIKey `json:"data"`
	}
	if err := json.Unmarshal([]byte(disabled.Body), &disabledPayload); err != nil {
		t.Fatal(err)
	}
	if len(disabledPayload.Data) != 2 {
		t.Fatalf("expected 2 disabled keys, got %d", len(disabledPayload.Data))
	}
	for _, key := range disabledPayload.Data {
		if key.Status != StatusDisabled {
			t.Fatalf("disabled filter leaked %q", key.Status)
		}
	}
}

func TestAdminAPIKeysKeywordFilterAndLegacyListing(t *testing.T) {
	store, app, adminToken := newAPIKeyFilterTestServer(t)
	if _, _, err := store.CreateAPIKey(defaultProjectID, APIKey{Name: "Searchable Needle", Status: StatusActive}, "thk_filter_needle"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.CreateAPIKey(defaultProjectID, APIKey{Name: "Unrelated Haystack", Status: StatusActive}, "thk_filter_haystack"); err != nil {
		t.Fatal(err)
	}

	keyword := doJSON(t, app, http.MethodGet, "/api/admin/api-keys?q=Needle&page_size=20", nil, adminToken)
	var keywordPayload struct {
		Data       []APIKey         `json:"data"`
		Pagination APIKeyPagination `json:"pagination"`
	}
	if err := json.Unmarshal([]byte(keyword.Body), &keywordPayload); err != nil {
		t.Fatal(err)
	}
	if len(keywordPayload.Data) != 1 || keywordPayload.Data[0].Name != "Searchable Needle" {
		t.Fatalf("keyword filter returned %+v", keywordPayload.Data)
	}
	if keywordPayload.Pagination.Total != 1 {
		t.Fatalf("keyword filter must apply before counting, got %+v", keywordPayload.Pagination)
	}

	legacy := doJSON(t, app, http.MethodGet, "/api/admin/api-keys", nil, adminToken)
	var legacyRaw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(legacy.Body), &legacyRaw); err != nil {
		t.Fatal(err)
	}
	if _, paged := legacyRaw["pagination"]; paged {
		t.Fatalf("callers without pagination parameters must keep the unpaginated response: %s", legacy.Body)
	}
	var legacyPayload struct {
		Data []APIKey `json:"data"`
	}
	if err := json.Unmarshal([]byte(legacy.Body), &legacyPayload); err != nil {
		t.Fatal(err)
	}
	if len(legacyPayload.Data) != 2 {
		t.Fatalf("expected every key without pagination parameters, got %d", len(legacyPayload.Data))
	}
}

func TestAdminAPIKeysRejectsInvalidStatusAndOutOfRangePage(t *testing.T) {
	store, app, adminToken := newAPIKeyFilterTestServer(t)
	if _, _, err := store.CreateAPIKey(defaultProjectID, APIKey{Name: "Only Key", Status: StatusActive}, "thk_filter_only"); err != nil {
		t.Fatal(err)
	}

	invalid := doJSON(t, app, http.MethodGet, "/api/admin/api-keys?status=expired", nil, adminToken)
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for an unknown status, got %d: %s", invalid.Code, invalid.Body)
	}
	var errorBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(invalid.Body), &errorBody); err != nil {
		t.Fatal(err)
	}
	if errorBody.Error.Code != "invalid_status" {
		t.Fatalf("expected invalid_status, got %q", errorBody.Error.Code)
	}

	outOfRange := doJSON(t, app, http.MethodGet, "/api/admin/api-keys?page=5&page_size=20", nil, adminToken)
	if outOfRange.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", outOfRange.Code, outOfRange.Body)
	}
	var payload struct {
		Data       []APIKey         `json:"data"`
		Pagination APIKeyPagination `json:"pagination"`
	}
	if err := json.Unmarshal([]byte(outOfRange.Body), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Data) != 0 || payload.Pagination.Total != 1 || payload.Pagination.TotalPages != 1 {
		t.Fatalf("out-of-range page must return an empty slice with totals, got %+v", payload)
	}
}

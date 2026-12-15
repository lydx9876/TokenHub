package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestAdminAPIKeyPatchExpiresAtSetKeepAndClear(t *testing.T) {
	config := ConfigFromEnv()
	config.AdminToken = "dev_admin_token"
	config.BootstrapAdminPassword = "api-key-expiry-password"
	store := NewMemoryStoreWithConfig(config)
	if err := BootstrapBaseDataWithConfig(store, config); err != nil {
		t.Fatal(err)
	}
	server := NewWithConfig(store, config)
	t.Cleanup(func() { _ = server.Shutdown(context.Background()) })
	app := server.Handler()
	adminToken, _ := loginMethodRoutingAdmin(t, app, config.BootstrapAdminPassword)

	key, _, err := store.CreateAPIKey(defaultProjectID, APIKey{Name: "Expiry Patch Key", Status: StatusActive}, "thk_expiry_patch")
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/admin/api-keys/" + key.ID

	target := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	set := patchAPIKeyExpiry(t, app, adminToken, path, map[string]any{"expires_at": target})
	if set.ExpiresAt == nil || !set.ExpiresAt.Equal(target) {
		t.Fatalf("expected expiry %s, got %v", target, set.ExpiresAt)
	}

	kept := patchAPIKeyExpiry(t, app, adminToken, path, map[string]any{"name": "Expiry Patch Key"})
	if kept.ExpiresAt == nil || !kept.ExpiresAt.Equal(target) {
		t.Fatalf("omitting expires_at must keep %s, got %v", target, kept.ExpiresAt)
	}

	cleared := patchAPIKeyExpiry(t, app, adminToken, path, map[string]any{"expires_at": nil})
	if cleared.ExpiresAt != nil {
		t.Fatalf("explicit null must clear the expiry, got %v", cleared.ExpiresAt)
	}
}

func patchAPIKeyExpiry(t *testing.T, app http.Handler, token, path string, body map[string]any) APIKey {
	t.Helper()
	response := methodRoutingJSONRequest(t, app, http.MethodPatch, path, body, token)
	if response.Code != http.StatusOK {
		t.Fatalf("patch %s: expected 200, got %d: %s", path, response.Code, response.Body.String())
	}
	var key APIKey
	if err := json.NewDecoder(response.Body).Decode(&key); err != nil {
		t.Fatal(err)
	}
	return key
}

func TestApprovalAppliedAPIKeyCreateKeepsExpiry(t *testing.T) {
	store := NewMemoryStore()
	project := store.CreateProject(Project{Name: "Expiry Approval Project"})
	store.CreateResource("approval-flows", AdminResource{
		Name:   "Key approval",
		Status: StatusActive,
		Fields: map[string]any{
			"trigger":       "api_key_create",
			"approver_role": "admin",
		},
	})
	app := New(store).Handler()
	target := time.Now().UTC().Add(72 * time.Hour).Truncate(time.Second)

	created := doJSON(t, app, http.MethodPost, "/api/admin/projects/"+project.ID+"/keys", map[string]any{
		"name":       "approval-expiry",
		"expires_at": target,
	}, "")
	if created.Code != http.StatusAccepted {
		t.Fatalf("expected approval response, got %d: %s", created.Code, created.Body)
	}

	approvals := doJSON(t, app, http.MethodGet, "/api/admin/approvals", nil, "")
	if approvals.Code != http.StatusOK {
		t.Fatalf("expected approvals list, got %d: %s", approvals.Code, approvals.Body)
	}
	var list struct {
		Data []ApprovalRequest `json:"data"`
	}
	if err := json.Unmarshal([]byte(approvals.Body), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 {
		t.Fatalf("expected one pending approval, got %s", approvals.Body)
	}
	approved := doJSON(t, app, http.MethodPost, "/api/admin/approvals/"+list.Data[0].ID+"/approve", map[string]any{}, "")
	if approved.Code != http.StatusOK {
		t.Fatalf("expected approval apply, got %d: %s", approved.Code, approved.Body)
	}

	keys := store.ListAPIKeys()
	if len(keys) != 1 {
		t.Fatalf("expected one created key, got %d", len(keys))
	}
	if keys[0].ExpiresAt == nil || !keys[0].ExpiresAt.Equal(target) {
		t.Fatalf("approval-applied key must keep expiry %s, got %v", target, keys[0].ExpiresAt)
	}
}

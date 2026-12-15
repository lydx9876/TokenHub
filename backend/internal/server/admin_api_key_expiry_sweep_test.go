package server

import (
	"context"
	"sync"
	"testing"
	"time"
)

func newAPIKeyExpiryTestStore(t *testing.T) *GormStore {
	t.Helper()
	config := ConfigFromEnv()
	store := NewMemoryStoreWithConfig(config)
	if err := BootstrapBaseDataWithConfig(store, config); err != nil {
		t.Fatal(err)
	}
	return store
}

func createSweepTestKey(t *testing.T, store *GormStore, name, status string, expiresAt *time.Time) APIKey {
	t.Helper()
	key, _, err := store.CreateAPIKey(defaultProjectID, APIKey{
		Name:      name,
		Status:    status,
		ExpiresAt: expiresAt,
	}, NewID("thk_sweep"))
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func apiKeyStatus(t *testing.T, store *GormStore, id string) string {
	t.Helper()
	key, ok := store.GetAPIKey(id)
	if !ok {
		t.Fatalf("api key %s not found", id)
	}
	return key.Status
}

func TestDisableExpiredAPIKeysFlipsOnlyExpiredActiveKeys(t *testing.T) {
	store := newAPIKeyExpiryTestStore(t)
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	expiredActive := createSweepTestKey(t, store, "Expired Active", StatusActive, &past)
	futureActive := createSweepTestKey(t, store, "Future Active", StatusActive, &future)
	expiredDisabled := createSweepTestKey(t, store, "Expired Disabled", StatusDisabled, &past)
	noExpiry := createSweepTestKey(t, store, "No Expiry", StatusActive, nil)

	disabled, err := store.DisableExpiredAPIKeys(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(disabled) != 1 || disabled[0].ID != expiredActive.ID {
		t.Fatalf("expected only the expired active key to be disabled, got %#v", disabled)
	}
	if apiKeyStatus(t, store, expiredActive.ID) != StatusDisabled {
		t.Fatalf("expected expired key to be disabled")
	}
	if apiKeyStatus(t, store, futureActive.ID) != StatusActive {
		t.Fatalf("future key must stay active")
	}
	if apiKeyStatus(t, store, expiredDisabled.ID) != StatusDisabled {
		t.Fatalf("explicitly disabled key must stay disabled")
	}
	if apiKeyStatus(t, store, noExpiry.ID) != StatusActive {
		t.Fatalf("key without expiry must stay active")
	}

	again, err := store.DisableExpiredAPIKeys(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("second sweep must not disable the key again, got %#v", again)
	}

	if _, err := store.UpdateAPIKey(expiredActive.ID, APIKey{Status: StatusActive}); err != nil {
		t.Fatal(err)
	}
	reEnabled, err := store.DisableExpiredAPIKeys(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(reEnabled) != 1 || reEnabled[0].ID != expiredActive.ID {
		t.Fatalf("re-enabled past-expiry key must be disabled again, got %#v", reEnabled)
	}
}

func TestDisableExpiredAPIKeysDisablesOnceUnderConcurrency(t *testing.T) {
	store := newAPIKeyExpiryTestStore(t)
	now := time.Now().UTC()
	past := now.Add(-time.Minute)
	createSweepTestKey(t, store, "Concurrent Expired", StatusActive, &past)

	const workers = 8
	var wait sync.WaitGroup
	results := make(chan int, workers)
	for i := 0; i < workers; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			keys, err := store.DisableExpiredAPIKeys(now)
			if err != nil {
				results <- -1
				return
			}
			results <- len(keys)
		}()
	}
	wait.Wait()
	close(results)
	total := 0
	for count := range results {
		if count < 0 {
			t.Fatal("concurrent sweep returned an error")
		}
		total += count
	}
	if total != 1 {
		t.Fatalf("expected exactly one sweep to disable the key, got %d", total)
	}
}

func TestAPIKeyExpirySweepAuditsEachDisabledKeyOnce(t *testing.T) {
	store := newAPIKeyExpiryTestStore(t)
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	first := createSweepTestKey(t, store, "Sweep One", StatusActive, &past)
	second := createSweepTestKey(t, store, "Sweep Two", StatusActive, &past)
	future := now.Add(time.Hour)
	createSweepTestKey(t, store, "Sweep Future", StatusActive, &future)

	server := &Server{store: store}
	auditsBefore := len(store.ListAuditEvents())
	server.runAPIKeyExpirySweep(context.Background(), now)

	var disabledAudits []AuditEvent
	for _, event := range store.ListAuditEvents() {
		if event.Action == "disable_expired_api_key" {
			disabledAudits = append(disabledAudits, event)
		}
	}
	if len(disabledAudits) != 2 {
		t.Fatalf("expected one audit per disabled key, got %d", len(disabledAudits))
	}
	if got := len(store.ListAuditEvents()); got != auditsBefore+2 {
		t.Fatalf("expected exactly two new audit events, got %d", got-auditsBefore)
	}
	seen := map[string]bool{}
	for _, event := range disabledAudits {
		seen[event.ResourceID] = true
		if event.ResourceType != "api_key" || event.ActorName != "TokenHub Scheduler" || event.ActorRole != "system" {
			t.Fatalf("unexpected audit actor/resource: %#v", event)
		}
		if event.BeforeSnapshot == "" || event.AfterSnapshot == "" {
			t.Fatalf("sweep audit must carry before/after snapshots: %#v", event)
		}
	}
	if !seen[first.ID] || !seen[second.ID] {
		t.Fatalf("expected audits for both expired keys, got %#v", seen)
	}

	server.runAPIKeyExpirySweep(context.Background(), now)
	afterSecond := 0
	for _, event := range store.ListAuditEvents() {
		if event.Action == "disable_expired_api_key" && event.Status == "success" {
			afterSecond++
		}
	}
	if afterSecond != 2 {
		t.Fatalf("repeated sweep must not duplicate audit entries, got %d", afterSecond)
	}
}

func TestConfigAPIKeyExpirySweepDefaultsOff(t *testing.T) {
	t.Setenv("TOKENHUB_API_KEY_EXPIRY_SWEEP_ENABLED", "")
	t.Setenv("TOKENHUB_API_KEY_EXPIRY_SWEEP_INTERVAL_SECONDS", "")
	config := ConfigFromEnv()
	if config.APIKeyExpirySweepEnabled {
		t.Fatal("expiry sweep must default off so tests stay deterministic")
	}
	if config.APIKeyExpirySweepIntervalSeconds != defaultAPIKeyExpirySweepIntervalSeconds {
		t.Fatalf("unexpected default interval %d", config.APIKeyExpirySweepIntervalSeconds)
	}

	t.Setenv("TOKENHUB_API_KEY_EXPIRY_SWEEP_ENABLED", "true")
	t.Setenv("TOKENHUB_API_KEY_EXPIRY_SWEEP_INTERVAL_SECONDS", "60")
	config = ConfigFromEnv()
	if !config.APIKeyExpirySweepEnabled || config.APIKeyExpirySweepIntervalSeconds != 60 {
		t.Fatalf("env overrides not applied: %#v", config)
	}
}

func TestStartAPIKeyExpirySweepDisablesOnStart(t *testing.T) {
	store := newAPIKeyExpiryTestStore(t)
	past := time.Now().UTC().Add(-time.Minute)
	key := createSweepTestKey(t, store, "Startup Sweep", StatusActive, &past)

	server := &Server{store: store}
	server.startAPIKeyExpirySweep(time.Hour)
	defer func() {
		server.apiKeyExpiryCancel()
		<-server.apiKeyExpiryDone
	}()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if apiKeyStatus(t, store, key.ID) == StatusDisabled {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("startup sweep did not disable the expired key")
}

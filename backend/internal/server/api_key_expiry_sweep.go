package server

import (
	"context"
	"log"
	"time"
)

// defaultAPIKeyExpirySweepIntervalSeconds is the production cadence used when
// only the feature flag is set. The deployment templates set both variables.
const defaultAPIKeyExpirySweepIntervalSeconds = 300

// startAPIKeyExpirySweep disables expired keys once at startup and then on a
// fixed interval. The store update is conditional on the key still being
// active, so replicas racing each other disable a key once and only the
// winner writes the audit entry.
func (s *Server) startAPIKeyExpirySweep(interval time.Duration) {
	if interval <= 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.apiKeyExpiryCancel = cancel
	s.apiKeyExpiryDone = make(chan struct{})
	go func() {
		defer close(s.apiKeyExpiryDone)
		s.runAPIKeyExpirySweep(ctx, time.Now().UTC())
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				s.runAPIKeyExpirySweep(ctx, now.UTC())
			}
		}
	}()
}

func (s *Server) runAPIKeyExpirySweep(ctx context.Context, now time.Time) {
	keys, err := s.store.DisableExpiredAPIKeys(now)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("[tokenhub] API key expiry sweep failed: %v", err)
		}
		return
	}
	for _, key := range keys {
		s.store.RecordAuditEvent(AuditEvent{
			ActorUserID:  "system",
			ActorName:    "TokenHub Scheduler",
			ActorRole:    "system",
			Action:       "disable_expired_api_key",
			ResourceType: "api_key",
			ResourceID:   key.ID,
			Status:       "success",
			Message:      "API key disabled automatically because its expiry passed",
			BeforeSnapshot: auditSnapshotJSON(map[string]any{
				"status":     key.Status,
				"expires_at": key.ExpiresAt,
			}),
			AfterSnapshot: auditSnapshotJSON(map[string]any{"status": StatusDisabled}),
		})
	}
	if len(keys) > 0 {
		log.Printf("[tokenhub] disabled %d expired API keys", len(keys))
	}
}

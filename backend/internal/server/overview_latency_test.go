package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"testing"
	"time"
)

func directLatencySummary(latencies []int64) LatencySummary {
	if len(latencies) == 0 {
		return LatencySummary{}
	}
	sorted := append([]int64(nil), latencies...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	var total int64
	for _, latency := range sorted {
		total += latency
	}
	nearestRank := func(percent int64) int64 {
		rank := (int64(len(sorted))*percent + 99) / 100
		if rank < 1 {
			rank = 1
		}
		return sorted[rank-1]
	}
	return LatencySummary{
		AverageMS: int64(float64(total)/float64(len(sorted)) + 0.5),
		P50MS:     nearestRank(50),
		P95MS:     nearestRank(95),
		P99MS:     nearestRank(99),
	}
}

func TestOverviewLatencyPercentilesMatchDirectAggregate(t *testing.T) {
	store := NewMemoryStore()
	t.Cleanup(func() { _ = store.Close() })
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	projectLatencies := []int64{120, 40, 80, 200, 60, 100, 20, 160, 140, 180}
	for index, latency := range projectLatencies {
		log := RequestLog{
			ID:         fmt.Sprintf("latency_p1_%02d", index),
			ProjectID:  "p1",
			APIKeyID:   "k1",
			StatusCode: 200,
			LatencyMS:  latency,
			CreatedAt:  now,
		}
		if err := store.db.Create(&log).Error; err != nil {
			t.Fatal(err)
		}
	}
	outlier := RequestLog{
		ID: "latency_p2", ProjectID: "p2", APIKeyID: "k2", StatusCode: 200,
		LatencyMS: 5000, CreatedAt: now,
	}
	if err := store.db.Create(&outlier).Error; err != nil {
		t.Fatal(err)
	}

	global := UsageSummaryScope{Global: true}
	summary, progress, err := store.QueryOverviewSummary(t.Context(), UsageSummaryQuery{UsageRecords: global, RequestLogs: global})
	if err != nil {
		t.Fatal(err)
	}
	if !progress.Ready {
		t.Fatal("fresh inserts require backfill")
	}
	wantGlobal := directLatencySummary(append(projectLatencies, 5000))
	if summary.Latency != wantGlobal {
		t.Fatalf("global latency=%+v want %+v", summary.Latency, wantGlobal)
	}

	projectScope := UsageSummaryScope{ProjectIDs: []string{"p1"}}
	summary, _, err = store.QueryOverviewSummary(t.Context(), UsageSummaryQuery{UsageRecords: projectScope, RequestLogs: projectScope})
	if err != nil {
		t.Fatal(err)
	}
	wantProject := directLatencySummary(projectLatencies)
	if summary.Latency != wantProject {
		t.Fatalf("project latency=%+v want %+v", summary.Latency, wantProject)
	}

	emptyScope := UsageSummaryScope{ProjectIDs: []string{"missing"}}
	summary, progress, err = store.QueryOverviewSummary(t.Context(), UsageSummaryQuery{UsageRecords: emptyScope, RequestLogs: emptyScope})
	if err != nil {
		t.Fatal(err)
	}
	if !progress.Ready || summary.Latency != (LatencySummary{}) {
		t.Fatalf("empty scope latency=%+v progress=%+v", summary.Latency, progress)
	}
}

func TestOverviewEndpointExposesLatencySummary(t *testing.T) {
	store := NewMemoryStore()
	t.Cleanup(func() { _ = store.Close() })
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for index, latency := range []int64{10, 20, 30, 40} {
		log := RequestLog{
			ID: fmt.Sprintf("latency_endpoint_%02d", index), ProjectID: "p1", APIKeyID: "k1",
			StatusCode: 200, LatencyMS: latency, CreatedAt: now,
		}
		if err := store.db.Create(&log).Error; err != nil {
			t.Fatal(err)
		}
	}

	response := doJSON(t, New(store).Handler(), http.MethodGet, "/api/admin/overview", nil, "")
	if response.Code != http.StatusOK {
		t.Fatalf("response=%d %s", response.Code, response.Body)
	}
	var payload struct {
		Summary struct {
			Latency LatencySummary `json:"latency"`
		} `json:"summary"`
		Status OverviewSummaryStatus `json:"summary_status"`
	}
	if err := json.Unmarshal([]byte(response.Body), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Status.State != "ready" {
		t.Fatalf("status=%+v body=%s", payload.Status, response.Body)
	}
	want := directLatencySummary([]int64{10, 20, 30, 40})
	if payload.Summary.Latency != want {
		t.Fatalf("latency=%+v want %+v", payload.Summary.Latency, want)
	}
}

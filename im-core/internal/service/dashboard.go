package service

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	wfconfig "github.com/sprinklr/im-core/config"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

// DashboardAggregationWindow defines the time window for dashboard metrics.
type DashboardAggregationWindow struct {
	Since time.Time
	Until time.Time
}

// DefaultAggregationWindow returns the default 30-day aggregation window.
func DefaultAggregationWindow() DashboardAggregationWindow {
	now := time.Now().UTC()
	return DashboardAggregationWindow{
		Since: now.AddDate(0, 0, -30),
		Until: now,
	}
}

// DashboardResponse is the top-level dashboard payload.
type DashboardResponse struct {
	Overview        OverviewMetrics         `json:"overview"`
	WorkflowMetrics []WorkflowMetric        `json:"workflow_metrics"`
	ActiveIncidents []ActiveIncidentSummary `json:"active_incidents"`
	Trends          DashboardTrends         `json:"trends"`
}

// OverviewMetrics contains the four key incident counters.
type OverviewMetrics struct {
	ActiveIncidents   int64 `json:"active_incidents"`
	CriticalIncidents int64 `json:"critical_incidents"`
	CreatedToday      int64 `json:"created_today"`
	ResolvedToday     int64 `json:"resolved_today"`
}

// WorkflowMetric represents a single workflow metric derived from workflow config.
type WorkflowMetric struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Value   *float64 `json:"value"`
	Unit    string   `json:"unit"`
	Samples int64    `json:"samples"`
}

// DashboardTrends contains fixed-window monthly trend series for charts.
type DashboardTrends struct {
	IncidentVolume           []MonthlyTrendPoint            `json:"incident_volume"`
	IncidentVolumeBySeverity map[string][]MonthlyTrendPoint `json:"incident_volume_by_severity"`
	CustomersImpacted        []MonthlyTrendPoint            `json:"customers_impacted"`
}

// MonthlyTrendPoint represents a single monthly chart point.
type MonthlyTrendPoint struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

// ActiveIncidentSummary is a lightweight incident summary for the active list.
type ActiveIncidentSummary struct {
	ID           string    `json:"id"`
	DisplayID    string    `json:"display_id"`
	Title        string    `json:"title"`
	Severity     string    `json:"severity"`
	Team         string    `json:"team"`
	Service      string    `json:"service"`
	CurrentState string    `json:"current_state"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// DashboardService aggregates dashboard data from incident and workflow sources.
type DashboardService struct {
	db *gorm.DB
	wf *wfconfig.WorkflowConfig
}

// NewDashboardService creates a new dashboard aggregation service.
func NewDashboardService(db *gorm.DB, wf *wfconfig.WorkflowConfig) *DashboardService {
	return &DashboardService{db: db, wf: wf}
}

// GetDashboard returns the complete dashboard payload.
func (s *DashboardService) GetDashboard(window DashboardAggregationWindow) (*DashboardResponse, error) {
	overview, err := s.computeOverview(window)
	if err != nil {
		return nil, err
	}

	workflowMetrics, err := s.computeWorkflowMetrics(window)
	if err != nil {
		return nil, err
	}

	// MTTD is recorded manually per incident (in the lifecycle panel) and stored
	// in incident metadata. Aggregate it here so the dashboard reflects the
	// real per-incident values rather than a placeholder.
	mttdAvg, mttdSamples, err := s.computeMTTD(window)
	if err != nil {
		return nil, err
	}
	workflowMetrics = append([]WorkflowMetric{{
		Key:     "mttd",
		Label:   "MTTD",
		Value:   mttdAvg,
		Unit:    "seconds",
		Samples: mttdSamples,
	}}, workflowMetrics...)

	activeIncidents, err := s.computeActiveIncidents()
	if err != nil {
		return nil, err
	}

	trends, err := s.computeTrends(window)
	if err != nil {
		return nil, err
	}

	return &DashboardResponse{
		Overview:        overview,
		WorkflowMetrics: workflowMetrics,
		ActiveIncidents: activeIncidents,
		Trends:          trends,
	}, nil
}

// computeOverview calculates the four overview counters.
func (s *DashboardService) computeOverview(window DashboardAggregationWindow) (OverviewMetrics, error) {
	terminalStates := s.terminalStateNames()

	var overview OverviewMetrics

	// Active incidents: current_state is NOT terminal.
	// When no terminal states are defined, every incident is considered active.
	activeQuery := s.db.Model(&models.Incident{})
	if len(terminalStates) > 0 {
		activeQuery = activeQuery.Where("current_state NOT IN ?", terminalStates)
	}
	if err := activeQuery.Count(&overview.ActiveIncidents).Error; err != nil {
		return overview, err
	}

	// Critical incidents: active AND severity is P1 or P2
	criticalQuery := s.db.Model(&models.Incident{})
	if len(terminalStates) > 0 {
		criticalQuery = criticalQuery.Where("current_state NOT IN ?", terminalStates)
	}
	if err := criticalQuery.
		Where("LOWER(severity) IN ?", []string{"p1", "p2", "sev0", "sev1", "sev2", "critical", "high"}).
		Count(&overview.CriticalIncidents).Error; err != nil {
		return overview, err
	}

	// Created today: created_at within current UTC day
	todayStart := startOfDayUTC(time.Now().UTC())
	todayEnd := todayStart.AddDate(0, 0, 1)
	if err := s.db.Model(&models.Incident{}).
		Where("created_at >= ? AND created_at < ?", todayStart, todayEnd).
		Count(&overview.CreatedToday).Error; err != nil {
		return overview, err
	}

	// Resolved today: transitioned into a terminal state during current day
	// Use StateTiming records where state is terminal
	resolvedQuery := s.db.Table("state_timings").
		Select("COUNT(DISTINCT incident_id)").
		Joins("JOIN incidents ON incidents.id = state_timings.incident_id").
		Where("state_timings.state IN ?", terminalStates).
		Where("state_timings.entered_at >= ? AND state_timings.entered_at < ?", todayStart, todayEnd)

	// Only count incidents that are currently in a terminal state
	resolvedQuery = resolvedQuery.Where("incidents.current_state IN ?", terminalStates)

	if err := resolvedQuery.Count(&overview.ResolvedToday).Error; err != nil {
		return overview, err
	}

	return overview, nil
}

// computeWorkflowMetrics calculates workflow metrics from timing labels.
// Always returns every metric defined in workflow configuration, even when
// no qualifying incidents exist to calculate a value.
// Metrics are returned in the order defined by workflow transitions.
// Uses a single aggregation query (GROUP BY state) instead of N+1 queries.
func (s *DashboardService) computeWorkflowMetrics(window DashboardAggregationWindow) ([]WorkflowMetric, error) {
	if s.wf == nil {
		return nil, nil
	}

	timingKeyToLabel := s.wf.TimingLabels
	timingKeyToState := s.buildTimingKeyToStateMap()

	// Build metrics in workflow transition order
	metrics := make([]WorkflowMetric, 0, len(timingKeyToLabel))
	statesNeeded := make(map[string]bool)

	for _, transition := range s.wf.Transitions {
		if transition.TimingKey == "" {
			continue
		}

		label, hasLabel := timingKeyToLabel[transition.TimingKey]
		if !hasLabel {
			continue
		}

		stateName, hasState := timingKeyToState[transition.TimingKey]

		metric := WorkflowMetric{
			Key:   transition.TimingKey,
			Label: label,
			Unit:  "seconds",
		}

		if hasState && s.db != nil {
			statesNeeded[stateName] = true
		}

		metrics = append(metrics, metric)
	}

	// Single aggregation query for all metrics at once
	if len(statesNeeded) > 0 {
		type timingResult struct {
			State      string
			AvgSeconds *float64
			Samples    int64
		}

		var results []timingResult

		states := make([]string, 0, len(statesNeeded))
		for state := range statesNeeded {
			states = append(states, state)
		}

		query := s.db.Table("state_timings").
			Select("state_timings.state as state, AVG(EXTRACT(EPOCH FROM (state_timings.entered_at - incidents.created_at))) as avg_seconds, COUNT(*) as samples").
			Joins("JOIN incidents ON incidents.id = state_timings.incident_id").
			Where("state_timings.state IN ?", states).
			Where("incidents.created_at >= ?", window.Since).
			Where("incidents.created_at <= ?", window.Until).
			Group("state_timings.state").
			Scan(&results)

		if query.Error != nil {
			return nil, query.Error
		}

		// Map results back to metrics
		stateToResult := make(map[string]*timingResult, len(results))
		for i := range results {
			stateToResult[results[i].State] = &results[i]
		}

		for i := range metrics {
			stateName := timingKeyToState[metrics[i].Key]
			if r, ok := stateToResult[stateName]; ok {
				metrics[i].Samples = r.Samples
				if r.Samples > 0 && r.AvgSeconds != nil {
					rounded := roundTo2(*r.AvgSeconds)
					metrics[i].Value = &rounded
				}
			}
		}
	}

	return metrics, nil
}

// computeActiveIncidents returns lightweight summaries of active incidents.
// Sorting is done in SQL using CASE WHEN for severity ranking.
func (s *DashboardService) computeActiveIncidents() ([]ActiveIncidentSummary, error) {
	terminalStates := s.terminalStateNames()

	var incidents []models.Incident
	query := s.db.Model(&models.Incident{})
	if len(terminalStates) > 0 {
		query = query.Where("current_state NOT IN ?", terminalStates)
	}
	if err := query.
		Order(severityOrderSQL() + ", created_at ASC").
		Find(&incidents).Error; err != nil {
		return nil, err
	}

	summaries := make([]ActiveIncidentSummary, 0, len(incidents))
	for _, inc := range incidents {
		summaries = append(summaries, ActiveIncidentSummary{
			ID:           inc.ID.String(),
			DisplayID:    inc.DisplayID,
			Title:        inc.Title,
			Severity:     inc.Severity,
			Team:         inc.Team,
			Service:      inc.Service,
			CurrentState: inc.CurrentState,
			CreatedAt:    inc.CreatedAt,
			UpdatedAt:    inc.UpdatedAt,
		})
	}

	return summaries, nil
}

// computeTrends returns monthly incident and impacted customer counts for the
// last six UTC calendar months, including the current month.
func (s *DashboardService) computeTrends(window DashboardAggregationWindow) (DashboardTrends, error) {
	buckets := buildSixMonthBuckets(window.Until)
	trends := DashboardTrends{
		IncidentVolume:           emptyTrendPoints(buckets),
		IncidentVolumeBySeverity: emptySeverityTrendPoints(buckets),
		CustomersImpacted:        emptyTrendPoints(buckets),
	}
	if s.db == nil {
		return trends, nil
	}

	start := buckets[0].Start
	end := buckets[len(buckets)-1].Start.AddDate(0, 1, 0)
	monthExpr := monthKeySQL(s.db)

	var volumeRows []monthlyTrendResult
	if err := s.db.Table("incidents").
		Select(monthExpr+" AS month_key, COUNT(*) AS count").
		Where("created_at >= ? AND created_at < ?", start, end).
		Group("month_key").
		Scan(&volumeRows).Error; err != nil {
		return trends, err
	}
	mergeTrendRows(trends.IncidentVolume, buckets, volumeRows)

	var severityRows []monthlySeverityTrendResult
	severityExpr := severityBucketSQL()
	if err := s.db.Table("incidents").
		Select(monthExpr+" AS month_key, "+severityExpr+" AS severity, COUNT(*) AS count").
		Where("created_at >= ? AND created_at < ?", start, end).
		Group("month_key, " + severityExpr).
		Scan(&severityRows).Error; err != nil {
		return trends, err
	}
	mergeSeverityTrendRows(trends.IncidentVolumeBySeverity, buckets, severityRows)

	var customerRows []monthlyTrendResult
	if err := s.db.Raw(customersImpactedTrendSQL(s.db), start, end, start, end, start, end, start, end).Scan(&customerRows).Error; err != nil {
		return trends, err
	}
	mergeTrendRows(trends.CustomersImpacted, buckets, customerRows)

	return trends, nil
}

// computeMTTD aggregates the manually-recorded MTTD value across incidents in
// the window. The value lives in incident metadata (extended_details.mttd,
// falling back to a top-level mttd key) as a human-friendly duration string
// like "1m 15s". Returns the average in seconds and the number of incidents
// that had a parseable value.
func (s *DashboardService) computeMTTD(window DashboardAggregationWindow) (*float64, int64, error) {
	if s.db == nil {
		return nil, 0, nil
	}
	var rows []struct {
		Mttd string
	}
	if err := s.db.Table("incidents").
		Select("COALESCE(NULLIF(metadata->'extended_details'->>'mttd', ''), metadata->>'mttd') AS mttd").
		Where("created_at >= ? AND created_at <= ?", window.Since, window.Until).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}

	var total float64
	var samples int64
	for _, r := range rows {
		secs, ok := parseDurationToSeconds(r.Mttd)
		if !ok {
			continue
		}
		total += secs
		samples++
	}

	if samples == 0 {
		return nil, 0, nil
	}

	avg := roundTo2(total / float64(samples))
	return &avg, samples, nil
}

var durationTokenRe = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*([hms])`)

// parseDurationToSeconds parses duration strings such as "1m 15s", "2h 3m",
// "45s" or "1h" into seconds. A bare number is treated as minutes. Returns
// ok=false when nothing parseable is found.
func parseDurationToSeconds(raw string) (float64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}

	matches := durationTokenRe.FindAllStringSubmatch(raw, -1)
	if len(matches) == 0 {
		if v, err := strconv.ParseFloat(raw, 64); err == nil {
			return v * 60, true
		}
		return 0, false
	}

	var total float64
	for _, m := range matches {
		val, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			continue
		}
		switch strings.ToLower(m[2]) {
		case "h":
			total += val * 3600
		case "m":
			total += val * 60
		case "s":
			total += val
		}
	}
	return total, true
}

// severityOrderSQL returns a SQL CASE expression for ordering incidents
// by severity (P1/critical first, then P2, P3, P4, then unknown).
func severityOrderSQL() string {
	return `CASE LOWER(severity)
		WHEN 'p1' THEN 0
		WHEN 'sev0' THEN 0
		WHEN 'critical' THEN 0
		WHEN 'p2' THEN 1
		WHEN 'sev1' THEN 1
		WHEN 'high' THEN 1
		WHEN 'p3' THEN 2
		WHEN 'sev2' THEN 2
		WHEN 'medium' THEN 2
		WHEN 'p4' THEN 3
		WHEN 'sev3' THEN 3
		WHEN 'low' THEN 3
		ELSE 4
	END`
}

// terminalStateNames returns the names of all terminal states from workflow config.
func (s *DashboardService) terminalStateNames() []string {
	if s.wf == nil {
		return []string{}
	}
	var terminals []string
	for _, state := range s.wf.States {
		if state.IsTerminal {
			terminals = append(terminals, state.Name)
		}
	}
	return terminals
}

// buildTimingKeyToStateMap builds a reverse map from timing_key to the state name
// that is entered when that timing key fires.
func (s *DashboardService) buildTimingKeyToStateMap() map[string]string {
	if s.wf == nil {
		return nil
	}
	result := make(map[string]string)
	for _, transition := range s.wf.Transitions {
		if transition.TimingKey != "" {
			result[transition.TimingKey] = transition.To
		}
	}
	return result
}

// startOfDayUTC returns the start of the given day in UTC.
func startOfDayUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

type monthBucket struct {
	Start time.Time
	Key   string
	Label string
}

type monthlyTrendResult struct {
	MonthKey string
	Count    int64
}

type monthlySeverityTrendResult struct {
	MonthKey string
	Severity string
	Count    int64
}

var dashboardTrendSeverities = []string{"SEV0", "SEV1", "SEV2", "SEV3"}

func buildSixMonthBuckets(reference time.Time) []monthBucket {
	if reference.IsZero() {
		reference = time.Now().UTC()
	}
	currentMonth := startOfMonthUTC(reference.UTC())
	firstMonth := currentMonth.AddDate(0, -5, 0)

	buckets := make([]monthBucket, 0, 6)
	for i := 0; i < 6; i++ {
		start := firstMonth.AddDate(0, i, 0)
		buckets = append(buckets, monthBucket{
			Start: start,
			Key:   start.Format("2006-01"),
			Label: start.Format("Jan"),
		})
	}
	return buckets
}

func emptyTrendPoints(buckets []monthBucket) []MonthlyTrendPoint {
	points := make([]MonthlyTrendPoint, 0, len(buckets))
	for _, bucket := range buckets {
		points = append(points, MonthlyTrendPoint{Month: bucket.Label})
	}
	return points
}

func emptySeverityTrendPoints(buckets []monthBucket) map[string][]MonthlyTrendPoint {
	result := make(map[string][]MonthlyTrendPoint, len(dashboardTrendSeverities))
	for _, severity := range dashboardTrendSeverities {
		result[severity] = emptyTrendPoints(buckets)
	}
	return result
}

func mergeTrendRows(points []MonthlyTrendPoint, buckets []monthBucket, rows []monthlyTrendResult) {
	indexByKey := make(map[string]int, len(buckets))
	for i, bucket := range buckets {
		indexByKey[bucket.Key] = i
	}
	for _, row := range rows {
		if i, ok := indexByKey[row.MonthKey]; ok {
			points[i].Count = row.Count
		}
	}
}

func mergeSeverityTrendRows(seriesBySeverity map[string][]MonthlyTrendPoint, buckets []monthBucket, rows []monthlySeverityTrendResult) {
	indexByKey := make(map[string]int, len(buckets))
	for i, bucket := range buckets {
		indexByKey[bucket.Key] = i
	}
	for _, row := range rows {
		points, ok := seriesBySeverity[row.Severity]
		if !ok {
			continue
		}
		if i, ok := indexByKey[row.MonthKey]; ok {
			points[i].Count = row.Count
		}
	}
}

func startOfMonthUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func monthKeySQL(db *gorm.DB) string {
	if db != nil && db.Dialector.Name() == "sqlite" {
		return "strftime('%Y-%m', created_at)"
	}
	return "to_char(date_trunc('month', created_at AT TIME ZONE 'UTC'), 'YYYY-MM')"
}

func severityBucketSQL() string {
	return `CASE LOWER(severity)
		WHEN 'sev0' THEN 'SEV0'
		WHEN 'p0' THEN 'SEV0'
		WHEN 'critical' THEN 'SEV0'
		WHEN 'blocker' THEN 'SEV0'
		WHEN 'highest' THEN 'SEV0'
		WHEN 'sev1' THEN 'SEV1'
		WHEN 'p1' THEN 'SEV1'
		WHEN 'high' THEN 'SEV1'
		WHEN 'sev2' THEN 'SEV2'
		WHEN 'p2' THEN 'SEV2'
		WHEN 'medium' THEN 'SEV2'
		WHEN 'sev3' THEN 'SEV3'
		WHEN 'p3' THEN 'SEV3'
		WHEN 'low' THEN 'SEV3'
		ELSE NULL
	END`
}

func customersImpactedTrendSQL(db *gorm.DB) string {
	if db != nil && db.Dialector.Name() == "sqlite" {
		return `
WITH customer_values AS (
	SELECT strftime('%Y-%m', created_at) AS month_key, json_each.value AS customer_value
	FROM incidents, json_each(incidents.metadata, '$.extended_details.customers')
	WHERE created_at >= ? AND created_at < ?
		AND json_type(incidents.metadata, '$.extended_details.customers') = 'array'
	UNION ALL
	SELECT strftime('%Y-%m', created_at) AS month_key, json_extract(metadata, '$.extended_details.customers') AS customer_value
	FROM incidents
	WHERE created_at >= ? AND created_at < ?
		AND json_type(metadata, '$.extended_details.customers') = 'text'
	UNION ALL
	SELECT strftime('%Y-%m', created_at) AS month_key, json_each.value AS customer_value
	FROM incidents, json_each(incidents.metadata, '$.extended_details.customer')
	WHERE created_at >= ? AND created_at < ?
		AND json_type(incidents.metadata, '$.extended_details.customer') = 'array'
	UNION ALL
	SELECT strftime('%Y-%m', created_at) AS month_key, json_extract(metadata, '$.extended_details.customer') AS customer_value
	FROM incidents
	WHERE created_at >= ? AND created_at < ?
		AND json_type(metadata, '$.extended_details.customer') = 'text'
)
SELECT month_key, COUNT(DISTINCT normalized_customer) AS count
FROM (
	SELECT month_key, LOWER(TRIM(CAST(customer_value AS TEXT))) AS normalized_customer
	FROM customer_values
) normalized
WHERE normalized_customer <> ''
GROUP BY month_key`
	}

	return `
WITH customer_values AS (
	SELECT to_char(date_trunc('month', incidents.created_at AT TIME ZONE 'UTC'), 'YYYY-MM') AS month_key, customers.customer_value
	FROM incidents
	CROSS JOIN LATERAL jsonb_array_elements_text(
		CASE
			WHEN jsonb_typeof(incidents.metadata->'extended_details'->'customers') = 'array'
			THEN incidents.metadata->'extended_details'->'customers'
			ELSE '[]'::jsonb
		END
	) AS customers(customer_value)
	WHERE incidents.created_at >= ? AND incidents.created_at < ?
	UNION ALL
	SELECT to_char(date_trunc('month', incidents.created_at AT TIME ZONE 'UTC'), 'YYYY-MM') AS month_key, incidents.metadata->'extended_details'->>'customers' AS customer_value
	FROM incidents
	WHERE incidents.created_at >= ? AND incidents.created_at < ?
		AND jsonb_typeof(incidents.metadata->'extended_details'->'customers') = 'string'
	UNION ALL
	SELECT to_char(date_trunc('month', incidents.created_at AT TIME ZONE 'UTC'), 'YYYY-MM') AS month_key, customer.customer_value
	FROM incidents
	CROSS JOIN LATERAL jsonb_array_elements_text(
		CASE
			WHEN jsonb_typeof(incidents.metadata->'extended_details'->'customer') = 'array'
			THEN incidents.metadata->'extended_details'->'customer'
			ELSE '[]'::jsonb
		END
	) AS customer(customer_value)
	WHERE incidents.created_at >= ? AND incidents.created_at < ?
	UNION ALL
	SELECT to_char(date_trunc('month', incidents.created_at AT TIME ZONE 'UTC'), 'YYYY-MM') AS month_key, incidents.metadata->'extended_details'->>'customer' AS customer_value
	FROM incidents
	WHERE incidents.created_at >= ? AND incidents.created_at < ?
		AND jsonb_typeof(incidents.metadata->'extended_details'->'customer') = 'string'
)
SELECT month_key, COUNT(DISTINCT normalized_customer) AS count
FROM (
	SELECT month_key, LOWER(BTRIM(customer_value)) AS normalized_customer
	FROM customer_values
) normalized
WHERE normalized_customer <> ''
GROUP BY month_key`
}

// roundTo2 rounds a float64 to 2 decimal places.
func roundTo2(val float64) float64 {
	return float64(int(val*100+0.5)) / 100
}

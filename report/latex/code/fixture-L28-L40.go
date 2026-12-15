func newDisplayRunRouter(t *testing.T) (*OpenAIRouter, map[string]string) {
	t.Helper()
	recorder := routerreplay.NewRecorder(store.NewMemoryStore(30, 0))
	recorder.SetCapturePolicy(true, true, 0)
	router := &OpenAIRouter{ReplayStoreShared: true, ReplayRecorder: recorder}
	start := time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)
	usd := "USD"
	cost := func(value float64) *float64 { return &value }
	tokens := func(value int) *int { return &value }
	claude := &store.AgentIdentity{Harness: store.HarnessClaudeCode}
	completed := func(id string, at int, model string, outcomes []routerreplay.Outcome) routerreplay.RoutingRecord {
		return routerreplay.RoutingRecord{
			ID: id, RequestID: "req-" + id, SessionID: "cc-display", Timestamp: start.Add(time.Duration(at) * time.Second),

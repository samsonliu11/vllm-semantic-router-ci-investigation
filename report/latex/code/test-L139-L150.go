func TestAReplayRunLinksItsRoutingMemory(t *testing.T) {
	router, _ := newDisplayRunRouter(t)
	var run routerreplay.RunResponse
	require.Equal(t, 200, replayAPIJSON(t, router, "/api/v1/observability/replays/run?session_id=cc-display", &run))
	require.Equal(t, routingMemorySessionRef("cc-display"), run.Run.RoutingMemoryRef)
	var runs routerreplay.RunListResponse
	require.Equal(t, 200, replayAPIJSON(t, router, "/api/v1/observability/replays/runs", &runs))
	require.NotEmpty(t, runs.Data)
	for _, summary := range runs.Data {
		require.Equal(t, routingMemorySessionRef(summary.SessionID), summary.RoutingMemoryRef)
	}
}

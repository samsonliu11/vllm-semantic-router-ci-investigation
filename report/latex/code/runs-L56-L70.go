	window, err := parseReplayRunsWindow(strings.TrimSpace(values.Get("since")), time.Now())
	if err != nil {
		return r.createErrorResponse(400, err.Error())
	}
	values.Del("since")
	query, err := parseRouterReplayListQuery(values.Encode())
	if err != nil {
		return r.createErrorResponse(400, err.Error())
	}
	key := query.filters.cacheKey() + "|" + window.String()
	list, refreshedAt, err := r.replayRuns.get(ctx, key, func(ctx context.Context) (replayRunList, error) {
		filters := query.filters
		filters.since, filters.hasSession = time.Now().Add(-window), true
		return r.queryRouterReplayRuns(ctx, filters)
	})

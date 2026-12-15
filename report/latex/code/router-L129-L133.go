	// replayAggregates keeps this generation's recent answers to the replay
	// aggregate, which scans the whole history, and replayRuns its last scan
	// of each window the runs list reads.
	replayAggregates replayReadCache[routerReplayAggregateResponse]
	replayRuns       replayWindowScans[replayRunList]

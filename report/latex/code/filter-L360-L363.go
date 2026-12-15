		!filters.hasSession || record.SessionID != "",
		matchesOptionalTurn(record, filters.turnID),
		matchesOptionalHarness(record, filters.harness),
		filters.since.IsZero() || !record.Timestamp.Before(filters.since),

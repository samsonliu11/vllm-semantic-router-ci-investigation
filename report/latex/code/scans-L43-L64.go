func (s *replayWindowScans[V]) get(ctx context.Context, key string, scan func(context.Context) (V, error)) (V, time.Time, error) {
	s.mu.Lock()
	now := time.Now()
	entry := s.entry(key, now)
	entry.readAt = now
	if entry.refreshing == nil && (entry.finished.IsZero() || now.Sub(entry.finished) >= replayWindowScanTTL) {
		entry.refreshing = make(chan struct{})
		go s.refresh(context.WithoutCancel(ctx), entry, scan)
	}
	if !entry.finished.IsZero() {
		value, finished := entry.value, entry.finished
		s.mu.Unlock()
		return value, finished, nil
	}
	refreshing := entry.refreshing
	s.mu.Unlock()
	var zero V
	select {
	case <-refreshing:
	case <-ctx.Done():
		return zero, time.Time{}, ctx.Err()
	}

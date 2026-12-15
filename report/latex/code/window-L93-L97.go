	var window time.Duration
	if days, ok := strings.CutSuffix(since, "d"); ok {
		if n, err := strconv.Atoi(days); err == nil && n > 0 && n <= 3650 {
			window = time.Duration(n) * 24 * time.Hour
		}

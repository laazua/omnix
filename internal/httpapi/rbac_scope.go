package httpapi

// missingPermissions returns target permissions not present in allowed.
func missingPermissions(target, allowed []string) []string {
	allow := make(map[string]struct{}, len(allowed))
	for _, p := range allowed {
		allow[p] = struct{}{}
	}
	seen := make(map[string]struct{}, len(target))
	var missing []string
	for _, p := range target {
		if _, ok := allow[p]; ok {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		missing = append(missing, p)
	}
	return missing
}

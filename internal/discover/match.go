package discover

import "strings"

func queryMatch(query, target string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	t := strings.ToLower(target)
	if q == "" {
		return true
	}
	return strings.Contains(t, q) || subsequenceMatch(q, t)
}

func subsequenceMatch(query, target string) bool {
	if query == "" {
		return true
	}
	q := 0
	for i := 0; i < len(target) && q < len(query); i++ {
		if target[i] == query[q] {
			q++
		}
	}
	return q == len(query)
}

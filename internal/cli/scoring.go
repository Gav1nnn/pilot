package cli

import (
	"strings"
	"time"

	"github.com/zhanggavin/pilot/internal/history"
)

func matchScore(query, target string) int {
	query = strings.ToLower(strings.TrimSpace(query))
	target = strings.ToLower(target)

	if query == "" {
		return 0
	}
	if query == target {
		return 300
	}
	score := 0
	if strings.HasPrefix(target, query) {
		score += 160
	}
	if strings.Contains(target, query) {
		score += 110
	}
	if subsequenceMatch(query, target) {
		score += 60
	}
	return score
}

func usageScore(entry history.Entry) int {
	score := min(entry.Count, 20) * 4
	if entry.LastUsed.IsZero() {
		return score
	}
	ago := time.Since(entry.LastUsed)
	switch {
	case ago < 24*time.Hour:
		score += 80
	case ago < 7*24*time.Hour:
		score += 50
	case ago < 30*24*time.Hour:
		score += 25
	default:
		score += 8
	}
	return score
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

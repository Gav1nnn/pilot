package cli

import (
	"testing"
	"time"

	"github.com/zhanggavin/pilot/internal/history"
)

func TestMatchScoreOrdering(t *testing.T) {
	exact := matchScore("gin", "gin")
	contains := matchScore("gin", "github.com/gin-gonic/gin")
	none := matchScore("gin", "cobra")

	if exact <= contains {
		t.Fatalf("expected exact match score > contains score, got exact=%d contains=%d", exact, contains)
	}
	if contains <= none {
		t.Fatalf("expected contains score > none score, got contains=%d none=%d", contains, none)
	}
}

func TestUsageScoreRecency(t *testing.T) {
	recent := usageScore(history.Entry{
		Count:    2,
		LastUsed: time.Now().Add(-2 * time.Hour),
	})
	old := usageScore(history.Entry{
		Count:    2,
		LastUsed: time.Now().Add(-60 * 24 * time.Hour),
	})
	if recent <= old {
		t.Fatalf("expected recent usage score > old usage score, got recent=%d old=%d", recent, old)
	}
}

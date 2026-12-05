package igdb

import (
	"strings"
	"testing"
	"time"
)

func TestCatalogQueryBuildsSegmentFiltersAndPagination(t *testing.T) {
	now := time.Date(2026, time.December, 5, 12, 0, 0, 0, time.UTC)

	recent, err := catalogQuery("recent", 500, 500, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"first_release_date >= 1672531200",
		"first_release_date <= 1796472000",
		"sort total_rating_count desc",
		"limit 500; offset 500;",
	} {
		if !strings.Contains(recent, expected) {
			t.Fatalf("query does not contain %q: %s", expected, recent)
		}
	}

	classic, err := catalogQuery("classic", 0, 100, now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(classic, "first_release_date < 1451606400") {
		t.Fatalf("classic cutoff missing from query: %s", classic)
	}
}

func TestCatalogQueryRejectsInvalidInput(t *testing.T) {
	now := time.Now()
	for _, test := range []struct {
		segment string
		offset  int
		limit   int
	}{
		{segment: "unknown", limit: 100},
		{segment: "popular", offset: -1, limit: 100},
		{segment: "popular", limit: 501},
	} {
		if _, err := catalogQuery(test.segment, test.offset, test.limit, now); err == nil {
			t.Fatalf("catalogQuery(%q, %d, %d) did not return an error", test.segment, test.offset, test.limit)
		}
	}
}

package comment

import (
	"testing"
	"time"
)

func TestFilterThreads(t *testing.T) {
	now := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

	threads := []ReviewThread{
		{
			Path:       "pkg/api/client.go",
			Line:       10,
			IsResolved: false,
			IsOutdated: false,
			Comments: []ReviewComment{
				{Author: "alice", Body: "fix this", CreatedAt: now},
				{Author: "charlie", Body: "will do", CreatedAt: now.Add(time.Hour)},
			},
		},
		{
			Path:       "pkg/api/server.go",
			Line:       20,
			IsResolved: true,
			IsOutdated: false,
			Comments: []ReviewComment{
				{Author: "bob", Body: "done", CreatedAt: now.Add(-24 * time.Hour)},
			},
		},
		{
			Path:       "README.md",
			Line:       5,
			IsResolved: false,
			IsOutdated: true,
			Comments: []ReviewComment{
				{Author: "alice", Body: "update docs", CreatedAt: now.Add(-48 * time.Hour)},
			},
		},
	}

	tests := []struct {
		name     string
		filter   Filter
		wantLen  int
		wantPath []string
	}{
		{
			name:     "no filter",
			filter:   Filter{},
			wantLen:  3,
			wantPath: []string{"pkg/api/client.go", "pkg/api/server.go", "README.md"},
		},
		{
			name:     "filter by author",
			filter:   Filter{Author: "alice"},
			wantLen:  2,
			wantPath: []string{"pkg/api/client.go", "README.md"},
		},
		{
			name:     "filter unresolved",
			filter:   Filter{Unresolved: boolPtr(true)},
			wantLen:  2,
			wantPath: []string{"pkg/api/client.go", "README.md"},
		},
		{
			name:     "filter resolved",
			filter:   Filter{Resolved: boolPtr(true)},
			wantLen:  1,
			wantPath: []string{"pkg/api/server.go"},
		},
		{
			name:     "filter outdated",
			filter:   Filter{Outdated: boolPtr(true)},
			wantLen:  1,
			wantPath: []string{"README.md"},
		},
		{
			name:     "filter by path glob *.go",
			filter:   Filter{Path: "*.go"},
			wantLen:  2,
			wantPath: []string{"pkg/api/client.go", "pkg/api/server.go"},
		},
		{
			name:     "filter by path glob exact",
			filter:   Filter{Path: "pkg/api/client.go"},
			wantLen:  1,
			wantPath: []string{"pkg/api/client.go"},
		},
		{
			name:     "filter by since",
			filter:   Filter{Since: timePtr(now.Add(-25 * time.Hour))},
			wantLen:  2,
			wantPath: []string{"pkg/api/client.go", "pkg/api/server.go"},
		},
		{
			name:     "filter by until",
			filter:   Filter{Until: timePtr(now.Add(-25 * time.Hour))},
			wantLen:  1,
			wantPath: []string{"README.md"},
		},
		{
			name:     "combined: unresolved + author",
			filter:   Filter{Unresolved: boolPtr(true), Author: "alice"},
			wantLen:  2,
			wantPath: []string{"pkg/api/client.go", "README.md"},
		},
		{
			name:     "author filters by thread starter only",
			filter:   Filter{Author: "charlie"},
			wantLen:  0,
			wantPath: nil,
		},
		{
			name:     "involves matches any participant",
			filter:   Filter{Involves: "charlie"},
			wantLen:  1,
			wantPath: []string{"pkg/api/client.go"},
		},
		{
			name:     "involves matches thread starter too",
			filter:   Filter{Involves: "alice"},
			wantLen:  2,
			wantPath: []string{"pkg/api/client.go", "README.md"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.filter.Threads(threads)
			if len(got) != tt.wantLen {
				t.Errorf("got %d threads, want %d", len(got), tt.wantLen)
			}
			for i, g := range got {
				if i < len(tt.wantPath) && g.Path != tt.wantPath[i] {
					t.Errorf("thread[%d].Path = %q, want %q", i, g.Path, tt.wantPath[i])
				}
			}
		})
	}
}

func TestFilterIssueComments(t *testing.T) {
	now := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

	comments := []IssueComment{
		{Author: "alice", Body: "looks good", CreatedAt: now},
		{Author: "bob", Body: "needs work", CreatedAt: now.Add(-24 * time.Hour)},
	}

	tests := []struct {
		name    string
		filter  Filter
		wantLen int
	}{
		{"no filter", Filter{}, 2},
		{"filter by author", Filter{Author: "alice"}, 1},
		{"filter by since", Filter{Since: timePtr(now.Add(-1 * time.Hour))}, 1},
		{"filter by path (ignored)", Filter{Path: "*.go"}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.filter.IssueComments(comments)
			if len(got) != tt.wantLen {
				t.Errorf("got %d comments, want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestMatchPath(t *testing.T) {
	tests := []struct {
		path    string
		pattern string
		want    bool
	}{
		{"pkg/api/client.go", "*.go", true},
		{"pkg/api/client.go", "client.go", true},
		{"pkg/api/client.go", "pkg/api/client.go", true},
		{"pkg/api/client.go", "*.md", false},
		{"README.md", "*.md", true},
	}

	for _, tt := range tests {
		t.Run(tt.path+"_"+tt.pattern, func(t *testing.T) {
			if got := matchPath(tt.path, tt.pattern); got != tt.want {
				t.Errorf("matchPath(%q, %q) = %v, want %v", tt.path, tt.pattern, got, tt.want)
			}
		})
	}
}

func boolPtr(v bool) *bool           { return &v }
func timePtr(v time.Time) *time.Time { return &v }

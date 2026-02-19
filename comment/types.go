package comment

import "time"

type ReviewThread struct {
	IsResolved bool
	IsOutdated bool
	ResolvedBy string
	Path       string
	Line       int
	StartLine  int
	DiffSide   string
	Comments   []ReviewComment
}

type ReviewComment struct {
	ID         string
	DatabaseID int
	Author     string
	Body       string
	URL        string
	DiffHunk   string
	CommitOID  string
	State      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	IsOutdated bool
}

type IssueComment struct {
	ID              string
	DatabaseID      int
	Author          string
	Body            string
	URL             string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	IsMinimized     bool
	MinimizedReason string
}

type PRComments struct {
	ReviewThreads []ReviewThread
	IssueComments []IssueComment
}

package client

import "time"

type PageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type Actor struct {
	Login string `json:"login"`
}

type Commit struct {
	AbbreviatedOID string `json:"abbreviatedOid"`
}

type GQLComment struct {
	ID         string    `json:"id"`
	DatabaseID int       `json:"databaseId"`
	Body       string    `json:"body"`
	Author     Actor     `json:"author"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	URL        string    `json:"url"`
	DiffHunk   string    `json:"diffHunk"`
	Commit     Commit    `json:"commit"`
	State      string    `json:"state"`
	Outdated   bool      `json:"outdated"`
}

type CommentsConnection struct {
	Nodes []GQLComment `json:"nodes"`
}

type ReviewThreadNode struct {
	IsResolved bool               `json:"isResolved"`
	IsOutdated bool               `json:"isOutdated"`
	ResolvedBy *Actor             `json:"resolvedBy"`
	Path       string             `json:"path"`
	Line       int                `json:"line"`
	StartLine  int                `json:"startLine"`
	DiffSide   string             `json:"diffSide"`
	Comments   CommentsConnection `json:"comments"`
}

type ReviewThreadsConnection struct {
	PageInfo PageInfo           `json:"pageInfo"`
	Nodes    []ReviewThreadNode `json:"nodes"`
}

type PullRequestReviewThreads struct {
	ReviewThreads ReviewThreadsConnection `json:"reviewThreads"`
}

type RepositoryReviewThreads struct {
	PullRequest PullRequestReviewThreads `json:"pullRequest"`
}

type ReviewThreadsResponse struct {
	Repository RepositoryReviewThreads `json:"repository"`
}

// Issue comments response types

type GQLIssueComment struct {
	ID              string    `json:"id"`
	DatabaseID      int       `json:"databaseId"`
	Body            string    `json:"body"`
	Author          Actor     `json:"author"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
	URL             string    `json:"url"`
	IsMinimized     bool      `json:"isMinimized"`
	MinimizedReason string    `json:"minimizedReason"`
}

type IssueCommentsConnection struct {
	PageInfo PageInfo          `json:"pageInfo"`
	Nodes    []GQLIssueComment `json:"nodes"`
}

type PullRequestIssueComments struct {
	Comments IssueCommentsConnection `json:"comments"`
}

type RepositoryIssueComments struct {
	PullRequest PullRequestIssueComments `json:"pullRequest"`
}

type IssueCommentsResponse struct {
	Repository RepositoryIssueComments `json:"repository"`
}

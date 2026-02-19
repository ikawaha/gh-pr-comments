package client

import _ "embed"

//go:embed query/review-thread.graphql
var reviewThreadsQuery string

//go:embed query/issue-comments.graphql
var issueCommentsQuery string

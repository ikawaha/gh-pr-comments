package client

import (
	"fmt"

	"github.com/cli/go-gh/v2/pkg/api"
	graphql "github.com/cli/shurcooL-graphql"

	"github.com/ikawaha/gh-pr-comments/comment"
)

type Client struct {
	gql *api.GraphQLClient
}

func New() (*Client, error) {
	gql, err := api.DefaultGraphQLClient()
	if err != nil {
		return nil, fmt.Errorf("creating GraphQL client: %w", err)
	}
	return &Client{gql: gql}, nil
}

func (c *Client) FetchReviewThreads(owner, repo string, number int) ([]comment.ReviewThread, error) {
	var allThreads []comment.ReviewThread
	var cursor *string

	for {
		variables := map[string]interface{}{
			"owner":  graphql.String(owner),
			"repo":   graphql.String(repo),
			"number": graphql.Int(number),
		}
		if cursor != nil {
			variables["cursor"] = graphql.String(*cursor)
		}

		var resp ReviewThreadsResponse
		if err := c.gql.Do(reviewThreadsQuery, variables, &resp); err != nil {
			return nil, fmt.Errorf("fetching review threads: %w", err)
		}

		conn := resp.Repository.PullRequest.ReviewThreads
		for _, node := range conn.Nodes {
			thread := convertThread(node)
			allThreads = append(allThreads, thread)
		}

		if !conn.PageInfo.HasNextPage {
			break
		}
		cursor = &conn.PageInfo.EndCursor
	}

	return allThreads, nil
}

func (c *Client) FetchIssueComments(owner, repo string, number int) ([]comment.IssueComment, error) {
	var allComments []comment.IssueComment
	var cursor *string

	for {
		variables := map[string]interface{}{
			"owner":  graphql.String(owner),
			"repo":   graphql.String(repo),
			"number": graphql.Int(number),
		}
		if cursor != nil {
			variables["cursor"] = graphql.String(*cursor)
		}

		var resp IssueCommentsResponse
		if err := c.gql.Do(issueCommentsQuery, variables, &resp); err != nil {
			return nil, fmt.Errorf("fetching issue comments: %w", err)
		}

		conn := resp.Repository.PullRequest.Comments
		for _, node := range conn.Nodes {
			c := convertIssueComment(node)
			allComments = append(allComments, c)
		}

		if !conn.PageInfo.HasNextPage {
			break
		}
		cursor = &conn.PageInfo.EndCursor
	}

	return allComments, nil
}

func convertThread(node ReviewThreadNode) comment.ReviewThread {
	thread := comment.ReviewThread{
		IsResolved: node.IsResolved,
		IsOutdated: node.IsOutdated,
		Path:       node.Path,
		Line:       node.Line,
		StartLine:  node.StartLine,
		DiffSide:   node.DiffSide,
	}
	if node.ResolvedBy != nil {
		thread.ResolvedBy = node.ResolvedBy.Login
	}
	for _, c := range node.Comments.Nodes {
		thread.Comments = append(thread.Comments, comment.ReviewComment{
			ID:         c.ID,
			DatabaseID: c.DatabaseID,
			Author:     c.Author.Login,
			Body:       c.Body,
			URL:        c.URL,
			DiffHunk:   c.DiffHunk,
			CommitOID:  c.Commit.AbbreviatedOID,
			State:      c.State,
			CreatedAt:  c.CreatedAt,
			UpdatedAt:  c.UpdatedAt,
			IsOutdated: c.Outdated,
		})
	}
	return thread
}

func convertIssueComment(node GQLIssueComment) comment.IssueComment {
	return comment.IssueComment{
		ID:              node.ID,
		DatabaseID:      node.DatabaseID,
		Author:          node.Author.Login,
		Body:            node.Body,
		URL:             node.URL,
		CreatedAt:       node.CreatedAt,
		UpdatedAt:       node.UpdatedAt,
		IsMinimized:     node.IsMinimized,
		MinimizedReason: node.MinimizedReason,
	}
}

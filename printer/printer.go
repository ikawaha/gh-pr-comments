package printer

import (
	"fmt"
	"io"
	"strings"

	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/term"

	"github.com/ikawaha/gh-pr-comments/comment"
)

func Print(w io.Writer, data comment.PRComments, fields []string) error {
	fields = resolveFields(fields)

	terminal := term.FromEnv()
	isTTY := terminal.IsTerminalOutput()
	width, _, _ := terminal.Size()
	if width == 0 {
		width = 120
	}

	t := tableprinter.New(w, isTTY, width)

	headers := make([]string, len(fields))
	for i, f := range fields {
		headers[i] = strings.ToUpper(f)
	}
	t.AddHeader(headers)

	for _, thread := range data.ReviewThreads {
		if len(thread.Comments) == 0 {
			continue
		}
		first := thread.Comments[0]
		for _, f := range fields {
			t.AddField(threadFieldValue(thread, first, f))
		}
		t.EndRow()
	}

	for _, c := range data.IssueComments {
		for _, f := range fields {
			t.AddField(issueCommentFieldValue(c, f))
		}
		t.EndRow()
	}

	return t.Render()
}

func threadFieldValue(thread comment.ReviewThread, c comment.ReviewComment, field string) string {
	switch field {
	case "path":
		return thread.Path
	case "line":
		if thread.Line > 0 {
			return fmt.Sprintf("%d", thread.Line)
		}
		return ""
	case "startLine":
		if thread.StartLine > 0 {
			return fmt.Sprintf("%d", thread.StartLine)
		}
		return ""
	case "author":
		return c.Author
	case "resolved":
		if thread.IsResolved {
			return "resolved"
		}
		return "unresolved"
	case "outdated":
		if thread.IsOutdated {
			return "outdated"
		}
		return ""
	case "body":
		return truncateBody(c.Body)
	case "url":
		return c.URL
	case "diffHunk":
		return c.DiffHunk
	case "commitOID":
		return c.CommitOID
	case "state":
		return c.State
	case "createdAt":
		return c.CreatedAt.Format("2006-01-02 15:04")
	case "updatedAt":
		return c.UpdatedAt.Format("2006-01-02 15:04")
	case "diffSide":
		return thread.DiffSide
	case "resolvedBy":
		return thread.ResolvedBy
	default:
		return ""
	}
}

func issueCommentFieldValue(c comment.IssueComment, field string) string {
	switch field {
	case "author":
		return c.Author
	case "body":
		return truncateBody(c.Body)
	case "url":
		return c.URL
	case "createdAt":
		return c.CreatedAt.Format("2006-01-02 15:04")
	case "updatedAt":
		return c.UpdatedAt.Format("2006-01-02 15:04")
	default:
		return ""
	}
}

func truncateBody(body string) string {
	body = strings.ReplaceAll(body, "\n", " ")
	body = strings.ReplaceAll(body, "\r", "")
	body = strings.TrimSpace(body)
	if len(body) > 80 {
		return body[:77] + "..."
	}
	return body
}

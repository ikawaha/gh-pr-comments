package comment

import (
	"path/filepath"
	"strings"
	"time"
)

type Filter struct {
	Author     string
	Involves   string
	Resolved   *bool
	Unresolved *bool
	Outdated   *bool
	Path       string
	Since      *time.Time
	Until      *time.Time
}

func (f Filter) IsEmpty() bool {
	return f.Author == "" &&
		f.Involves == "" &&
		f.Resolved == nil &&
		f.Unresolved == nil &&
		f.Outdated == nil &&
		f.Path == "" &&
		f.Since == nil &&
		f.Until == nil
}

func (f Filter) Threads(threads []ReviewThread) []ReviewThread {
	if f.IsEmpty() {
		return threads
	}
	var result []ReviewThread
	for _, thread := range threads {
		if f.matchThread(thread) {
			result = append(result, thread)
		}
	}
	return result
}

func (f Filter) IssueComments(comments []IssueComment) []IssueComment {
	if f.IsEmpty() {
		return comments
	}
	var result []IssueComment
	for _, c := range comments {
		if f.matchIssueComment(c) {
			result = append(result, c)
		}
	}
	return result
}

func (f Filter) matchThread(thread ReviewThread) bool {
	if f.Resolved != nil && *f.Resolved && !thread.IsResolved {
		return false
	}
	if f.Unresolved != nil && *f.Unresolved && thread.IsResolved {
		return false
	}
	if f.Outdated != nil && *f.Outdated && !thread.IsOutdated {
		return false
	}
	if f.Path != "" && !matchPath(thread.Path, f.Path) {
		return false
	}
	if f.Author != "" {
		if len(thread.Comments) == 0 || !strings.EqualFold(thread.Comments[0].Author, f.Author) {
			return false
		}
	}
	if f.Involves != "" && !threadHasAuthor(thread, f.Involves) {
		return false
	}
	if len(thread.Comments) > 0 {
		firstCreatedAt := thread.Comments[0].CreatedAt
		if f.Since != nil && firstCreatedAt.Before(*f.Since) {
			return false
		}
		if f.Until != nil && firstCreatedAt.After(*f.Until) {
			return false
		}
	}
	return true
}

func (f Filter) matchIssueComment(c IssueComment) bool {
	// resolved/unresolved/outdated/path filters don't apply to issue comments
	if f.Author != "" && !strings.EqualFold(c.Author, f.Author) {
		return false
	}
	if f.Involves != "" && !strings.EqualFold(c.Author, f.Involves) {
		return false
	}
	if f.Since != nil && c.CreatedAt.Before(*f.Since) {
		return false
	}
	if f.Until != nil && c.CreatedAt.After(*f.Until) {
		return false
	}
	return true
}

func threadHasAuthor(thread ReviewThread, author string) bool {
	for _, c := range thread.Comments {
		if strings.EqualFold(c.Author, author) {
			return true
		}
	}
	return false
}

func matchPath(path, pattern string) bool {
	if matched, _ := filepath.Match(pattern, path); matched {
		return true
	}
	base := filepath.Base(path)
	if matched, _ := filepath.Match(pattern, base); matched {
		return true
	}
	return false
}

package cmd

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/repository"

	gh "github.com/ikawaha/gh-pr-comments/client"
	"github.com/ikawaha/gh-pr-comments/comment"
	"github.com/ikawaha/gh-pr-comments/printer"
)

type option struct {
	repo          string
	author        string
	involves      string
	resolved      bool
	unresolved    bool
	outdated      bool
	path          string
	since         string
	until         string
	issueComments bool
	fields        string
	jsonOutput    bool

	flagSet *flag.FlagSet
}

func newOption() (*option, error) {
	var ret option
	ret.flagSet = flag.NewFlagSet("gh-pr-comments", flag.ContinueOnError)

	ret.flagSet.StringVar(&ret.repo, "repo", "", "Repository in OWNER/REPO format")
	ret.flagSet.StringVar(&ret.repo, "R", "", "Repository in OWNER/REPO format (shorthand)")
	ret.flagSet.StringVar(&ret.author, "author", "", "Filter by thread starter")
	ret.flagSet.StringVar(&ret.involves, "involves", "", "Filter by any participant in thread")
	ret.flagSet.BoolVar(&ret.resolved, "resolved", false, "Show only resolved threads")
	ret.flagSet.BoolVar(&ret.unresolved, "unresolved", false, "Show only unresolved threads")
	ret.flagSet.BoolVar(&ret.outdated, "outdated", false, "Show only outdated threads")
	ret.flagSet.StringVar(&ret.path, "path", "", "Filter by file path (glob pattern)")
	ret.flagSet.StringVar(&ret.since, "since", "", "Show comments since date (YYYY-MM-DD or RFC3339)")
	ret.flagSet.StringVar(&ret.until, "until", "", "Show comments until date (YYYY-MM-DD or RFC3339)")
	ret.flagSet.BoolVar(&ret.issueComments, "issue-comments", false, "Include PR general comments")
	ret.flagSet.StringVar(&ret.fields, "fields", "", "Comma-separated list of fields to display")
	ret.flagSet.BoolVar(&ret.jsonOutput, "json", false, "Output as JSON")

	ret.flagSet.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: gh-pr-comments <pr-number> [flags]\n\nFlags:\n")
		ret.flagSet.PrintDefaults()
	}
	args := os.Args[1:]
	if err := ret.flagSet.Parse(reorderArgs(args)); err != nil {
		return nil, err
	}
	if ret.flagSet.NArg() != 1 {
		ret.flagSet.Usage()
		return nil, fmt.Errorf("\nrequires exactly 1 argument: <pr-number>")
	}
	return &ret, nil
}

func Run() error {
	o, err := newOption()
	if err != nil {
		return err
	}
	return run(o, o.flagSet.Args())
}

func run(opts *option, args []string) error {
	prNumber, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid PR number: %s", args[0])
	}

	if opts.resolved && opts.unresolved {
		return fmt.Errorf("--resolved and --unresolved are mutually exclusive")
	}

	owner, repo, err := resolveRepo(opts.repo)
	if err != nil {
		return err
	}

	client, err := gh.New()
	if err != nil {
		return err
	}

	threads, err := client.FetchReviewThreads(owner, repo, prNumber)
	if err != nil {
		return err
	}

	var issueComments []comment.IssueComment
	if opts.issueComments {
		issueComments, err = client.FetchIssueComments(owner, repo, prNumber)
		if err != nil {
			return err
		}
	}

	filter, err := buildFilter(opts)
	if err != nil {
		return err
	}

	threads = filter.Threads(threads)
	if opts.issueComments {
		issueComments = filter.IssueComments(issueComments)
	}

	prComments := comment.PRComments{
		ReviewThreads: threads,
		IssueComments: issueComments,
	}

	if opts.jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(prComments)
	}

	var fields []string
	if opts.fields != "" {
		fields = strings.Split(opts.fields, ",")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		if err := printer.ValidateFields(fields); err != nil {
			return err
		}
	}

	return printer.Print(os.Stdout, prComments, fields)
}

func resolveRepo(repoFlag string) (string, string, error) {
	if repoFlag != "" {
		r, err := repository.Parse(repoFlag)
		if err != nil {
			return "", "", fmt.Errorf("invalid repository format: %w", err)
		}
		return r.Owner, r.Name, nil
	}
	r, err := repository.Current()
	if err != nil {
		return "", "", fmt.Errorf("unable to determine repository: %w", err)
	}
	return r.Owner, r.Name, nil
}

func buildFilter(opts *option) (comment.Filter, error) {
	f := comment.Filter{
		Author:   opts.author,
		Involves: opts.involves,
		Path:     opts.path,
	}

	if opts.resolved {
		f.Resolved = &opts.resolved
	}
	if opts.unresolved {
		f.Unresolved = &opts.unresolved
	}
	if opts.outdated {
		f.Outdated = &opts.outdated
	}

	if opts.since != "" {
		t, err := parseTime(opts.since)
		if err != nil {
			return f, fmt.Errorf("invalid --since value: %w", err)
		}
		f.Since = &t
	}
	if opts.until != "" {
		t, err := parseTime(opts.until)
		if err != nil {
			return f, fmt.Errorf("invalid --until value: %w", err)
		}
		f.Until = &t
	}

	return f, nil
}

// eg. ["704", "-R", "owner/repo"] → ["-R", "owner/repo", "704"]
func reorderArgs(args []string) []string {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return args
	}
	return append(args[1:], args[0])
}

func parseTime(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("expected YYYY-MM-DD or RFC3339 format, got %q", s)
}

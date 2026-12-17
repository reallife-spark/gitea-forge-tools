// Package forge issue/pr helpers expose the Gitea forge operations used by the
// skill layer. Output is JSON so agents can consume it without scraping text.
package forge

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	gitea "gitea.dev/sdk"
)

// parseRepoArg accepts only owner/repo; owners are required to avoid acting on
// the wrong namespace during forge operations.
func parseRepoArg(arg string) (string, string, error) {
	parts := strings.Split(strings.Trim(arg, "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("repository must be owner/repo, got %q", arg)
	}
	return parts[0], parts[1], nil
}

func issueStateType(value string) gitea.StateType {
	switch strings.ToLower(value) {
	case "closed":
		return gitea.StateClosed
	case "all":
		return gitea.StateAll
	default:
		return gitea.StateOpen
	}
}

func issueListType(kind string) gitea.IssueType {
	if kind == "pr" {
		return gitea.IssueTypePull
	}
	return gitea.IssueTypeIssue
}

func issueState(value string) (gitea.StateType, error) {
	switch strings.ToLower(value) {
	case "open", "", "closed", "all":
		return issueStateType(value), nil
	default:
		return "", fmt.Errorf("unknown state %q", value)
	}
}

func resolveLabelIDs(labels []*gitea.Label, names []string) ([]int64, error) {
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		found := false
		for _, label := range labels {
			if label.Name == name {
				ids = append(ids, label.ID)
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown label %q", name)
		}
	}
	return ids, nil
}

// issueDependencyLister is the read-only dependency surface needed by the CLI.
type issueDependencyLister interface {
	ListIssueDependencies(ctx context.Context, owner, repo string, index int64, opt gitea.ListIssueDependenciesOptions) ([]*gitea.Issue, *gitea.Response, error)
}

func listIssueDependencies(ctx context.Context, lister issueDependencyLister, owner, repo string, index int64) ([]*gitea.Issue, error) {
	if index <= 0 {
		return nil, fmt.Errorf("issue number must be positive")
	}
	// Page -1 asks Gitea for the full list; a truncated blocker list would
	// produce false "unblocked" triage results.
	issues, _, err := lister.ListIssueDependencies(ctx, owner, repo, index, gitea.ListIssueDependenciesOptions{
		ListOptions: gitea.ListOptions{Page: -1},
	})
	if err != nil {
		return nil, err
	}
	return issues, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// issuePRToken reads the migration token from the environment or, when unset,
// from the encrypted credential store through gitea-cred. It is never printed.
func issuePRToken() (string, error) {
	if token := os.Getenv("GITEA_TOKEN"); token != "" {
		return token, nil
	}
	out, err := exec.Command("gitea-cred", "gitea_token").Output()
	if err != nil {
		return "", fmt.Errorf("read gitea token from credential store: %w", err)
	}
	token := strings.TrimSpace(string(out))
	if token == "" {
		return "", fmt.Errorf("gitea credential store returned an empty token")
	}
	return token, nil
}

func newIssuePRClient(ctx context.Context) (*gitea.Client, error) {
	token, err := issuePRToken()
	if err != nil {
		return nil, err
	}
	return gitea.NewClient(envOrDefault("GITEA_URL", "http://10.66.0.3:10009/"), gitea.SetToken(token))
}

func readBody(flagBody, bodyFile string) (string, error) {
	if bodyFile != "" {
		data, err := os.ReadFile(bodyFile)
		if err != nil {
			return "", fmt.Errorf("read body file: %w", err)
		}
		return string(data), nil
	}
	return flagBody, nil
}

func printJSON(value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// reorderArgs lets agents put options after the positional owner/repo and
// issue number, as they naturally do in chat. Go's flag package stops at the
// first positional argument, so flags are moved ahead of positionals here.
func reorderArgs(args []string) []string {
	flags, positional := make([]string, 0, len(args)), make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	return append(flags, positional...)
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func labelsForRepo(ctx context.Context, client *gitea.Client, owner, repo string) ([]*gitea.Label, error) {
	labels, _, err := client.Repositories.ListRepoLabels(ctx, owner, repo, gitea.ListLabelsOptions{})
	return labels, err
}

// RunIssuePR dispatches gitea-issue and gitea-pr subcommands.
func usageError(kind string) error {
	return fmt.Errorf("usage: gitea-%s <list|view|%s>", kind, usageExtra(kind))
}

func RunIssuePR(ctx context.Context, kind string, args []string) error {
	if len(args) == 0 {
		return usageError(kind)
	}
	sub := args[0]
	if sub == "-h" || sub == "--help" || sub == "help" {
		return usageError(kind)
	}
	fs := newFlagSet(kind + " " + sub)
	repoArg := fs.String("repo", "", "repository as owner/repo (alternative to positional argument)")
	state := fs.String("state", "open", "open, closed or all")
	var labels stringList
	fs.Var(&labels, "label", "label name (repeatable)")
	labelNames := &labels
	title := fs.String("title", "", "title")
	body := fs.String("body", "", "body")
	bodyFile := fs.String("body-file", "", "read body from file")
	head := fs.String("head", "", "PR head branch")
	base := fs.String("base", "", "PR base branch")
	mergeStyle := fs.String("style", "merge", "merge, squash, rebase, rebase-merge or fast-forward-only")
	other := fs.String("other", "", "other issue as owner/repo#number for dependencies")
	assignee := fs.String("assignee", "", "username for issue assign")
	if err := fs.Parse(reorderArgs(args[1:])); err != nil {
		return err
	}
	positional := fs.Args()
	if *repoArg == "" && len(positional) > 0 {
		*repoArg = positional[0]
		positional = positional[1:]
	}
	owner, repo, err := parseRepoArg(*repoArg)
	if err != nil {
		return err
	}
	parsedState, err := issueState(*state)
	if err != nil {
		return err
	}
	index := int64(0)
	if len(positional) > 0 {
		index, err = strconv.ParseInt(strings.TrimPrefix(positional[0], "#"), 10, 64)
		if err != nil {
			return fmt.Errorf("invalid issue/PR number %q: %w", positional[0], err)
		}
	}

	// Validate the read-only query before touching the credential store so a
	// malformed invocation fails the same way in every environment.
	if kind+" "+sub == "issue dependencies" && index == 0 {
		return fmt.Errorf("dependencies requires an issue number")
	}

	client, err := newIssuePRClient(ctx)
	if err != nil {
		return err
	}

	switch kind + " " + sub {
	case "issue list", "pr list":
		opt := gitea.ListIssueOption{State: parsedState, Type: issueListType(kind)}
		if len(*labelNames) > 0 {
			labels, err := labelsForRepo(ctx, client, owner, repo)
			if err != nil {
				return err
			}
			ids, err := resolveLabelIDs(labels, *labelNames)
			if err != nil {
				return err
			}
			for _, id := range ids {
				for _, label := range labels {
					if label.ID == id {
						opt.Labels = append(opt.Labels, label.Name)
					}
				}
			}
		}
		issues, _, err := client.Issues.ListRepoIssues(ctx, owner, repo, opt)
		if err != nil {
			return err
		}
		return printJSON(issues)
	case "issue view", "pr view":
		if index == 0 {
			return fmt.Errorf("view requires an issue/PR number")
		}
		issue, _, err := client.Issues.GetIssue(ctx, owner, repo, index)
		if err != nil {
			return err
		}
		return printJSON(issue)
	case "issue create":
		text, err := readBody(*body, *bodyFile)
		if err != nil {
			return err
		}
		var ids []int64
		if len(*labelNames) > 0 {
			labels, err := labelsForRepo(ctx, client, owner, repo)
			if err != nil {
				return err
			}
			ids, err = resolveLabelIDs(labels, *labelNames)
			if err != nil {
				return err
			}
		}
		issue, _, err := client.Issues.CreateIssue(ctx, owner, repo, gitea.CreateIssueOption{
			Title: *title, Body: text, Labels: ids,
		})
		if err != nil {
			return err
		}
		return printJSON(issue)
	case "issue comment", "pr comment":
		if index == 0 {
			return fmt.Errorf("comment requires an issue/PR number")
		}
		text, err := readBody(*body, *bodyFile)
		if err != nil {
			return err
		}
		comment, _, err := client.Issues.CreateIssueComment(ctx, owner, repo, index, gitea.CreateIssueCommentOption{Body: text})
		if err != nil {
			return err
		}
		return printJSON(comment)
	case "issue close", "issue reopen":
		if index == 0 {
			return fmt.Errorf("%s requires an issue number", sub)
		}
		state := gitea.StateClosed
		if sub == "reopen" {
			state = gitea.StateOpen
		}
		issue, _, err := client.Issues.EditIssue(ctx, owner, repo, index, gitea.EditIssueOption{State: &state})
		if err != nil {
			return err
		}
		return printJSON(issue)
	case "issue label":
		if index == 0 || len(*labelNames) == 0 {
			return fmt.Errorf("label requires an issue number and at least one --label")
		}
		labels, err := labelsForRepo(ctx, client, owner, repo)
		if err != nil {
			return err
		}
		ids, err := resolveLabelIDs(labels, *labelNames)
		if err != nil {
			return err
		}
		applied, _, err := client.Issues.AddIssueLabels(ctx, owner, repo, index, gitea.IssueLabelsOption{Labels: ids})
		if err != nil {
			return err
		}
		return printJSON(applied)
	case "issue assign":
		if index == 0 || *assignee == "" {
			return fmt.Errorf("assign requires an issue number and --assignee")
		}
		issue, _, err := client.Issues.EditIssue(ctx, owner, repo, index, gitea.EditIssueOption{Assignees: []string{*assignee}})
		if err != nil {
			return err
		}
		return printJSON(issue)
	case "issue dependencies":
		if index == 0 {
			return fmt.Errorf("dependencies requires an issue number")
		}
		issues, err := listIssueDependencies(ctx, client.Issues, owner, repo, index)
		if err != nil {
			return err
		}
		return printJSON(issues)
	case "issue blocks", "issue blocked-by":
		if index == 0 || *other == "" {
			return fmt.Errorf("%s requires an issue number and --other owner/repo#number", sub)
		}
		otherOwner, otherRepo, otherIndex, err := parseOther(*other)
		if err != nil {
			return err
		}
		meta := gitea.IssueMeta{Index: otherIndex, Owner: otherOwner, Name: otherRepo}
		var affected *gitea.Issue
		if sub == "blocks" {
			affected, _, err = client.Issues.CreateIssueBlocking(ctx, owner, repo, index, meta)
		} else {
			affected, _, err = client.Issues.CreateIssueDependency(ctx, owner, repo, index, meta)
		}
		if err != nil {
			return err
		}
		return printJSON(affected)
	case "pr create":
		text, err := readBody(*body, *bodyFile)
		if err != nil {
			return err
		}
		if *head == "" || *base == "" || *title == "" {
			return fmt.Errorf("create requires --head, --base and --title")
		}
		pr, _, err := client.PullRequests.CreatePullRequest(ctx, owner, repo, gitea.CreatePullRequestOption{
			Head: *head, Base: *base, Title: *title, Body: text,
		})
		if err != nil {
			return err
		}
		return printJSON(pr)
	case "pr merge":
		if index == 0 {
			return fmt.Errorf("merge requires a PR number")
		}
		style, err := mergeStyleType(*mergeStyle)
		if err != nil {
			return err
		}
		merged, _, err := client.PullRequests.MergePullRequest(ctx, owner, repo, index, gitea.MergePullRequestOption{Style: style})
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"merged": merged})
	default:
		return fmt.Errorf("unknown %s subcommand %q", kind, sub)
	}
}

func parseOther(value string) (string, string, int64, error) {
	parts := strings.SplitN(value, "#", 2)
	if len(parts) != 2 {
		return "", "", 0, fmt.Errorf("--other must be owner/repo#number, got %q", value)
	}
	owner, repo, err := parseRepoArg(parts[0])
	if err != nil {
		return "", "", 0, err
	}
	index, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || index == 0 {
		return "", "", 0, fmt.Errorf("invalid --other number %q", parts[1])
	}
	return owner, repo, index, nil
}

func mergeStyleType(value string) (gitea.MergeStyle, error) {
	switch strings.ToLower(value) {
	case "merge":
		return gitea.MergeStyleMerge, nil
	case "squash":
		return gitea.MergeStyleSquash, nil
	case "rebase":
		return gitea.MergeStyleRebase, nil
	case "rebase-merge":
		return gitea.MergeStyleRebaseMerge, nil
	case "fast-forward-only":
		return gitea.MergeStyleFastForwardOnly, nil
	default:
		return "", fmt.Errorf("unknown merge style %q", value)
	}
}

func usageExtra(kind string) string {
	if kind == "issue" {
		return "create|comment|close|reopen|label|assign|dependencies|blocks|blocked-by"
	}
	return "create|comment|merge"
}

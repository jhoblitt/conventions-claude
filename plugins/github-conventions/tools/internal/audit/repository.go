package audit

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
)

// Repository is the part of a GitHub repository's settings this audit reads.
type Repository struct {
	FullName            string `json:"full_name"`
	DeleteBranchOnMerge bool   `json:"delete_branch_on_merge"`
	Description         string `json:"description"`
}

const (
	deleteBranchCanon = "delete_branch_on_merge is on: a merged PR's branch is deleted"
	descriptionCanon  = "the About description is set: one line on what the repository is"

	// descriptionArg is the placeholder the fix carries: the line is drafted
	// from the project, never by this tool.
	descriptionArg = `--description "<one line on what the repository is>"`
)

// repositoryRows answers both repository-settings rows from one lookup.
func repositoryRows(ctx context.Context, opts Options) []Row {
	if !opts.Remote {
		return []Row{
			skippedRow("repository", "delete-branch-on-merge", deleteBranchCanon),
			skippedRow("repository", "description", descriptionCanon),
		}
	}

	repo, err := opts.remoteLookup().Repository(ctx, opts.Dir)
	if err != nil {
		opts.Logger.WarnContext(ctx, "repository lookup failed", slog.Any("error", err))

		current := "gh api failed: " + err.Error()
		return []Row{
			gapRow("repository", "delete-branch-on-merge", current, deleteBranchCanon, repoEditFix("", "--delete-branch-on-merge")),
			gapRow("repository", "description", current, descriptionCanon, repoEditFix("", descriptionArg)),
		}
	}

	return []Row{deleteBranchRow(repo), descriptionRow(repo)}
}

func deleteBranchRow(repo Repository) Row {
	current := "delete_branch_on_merge: " + strconv.FormatBool(repo.DeleteBranchOnMerge)
	if repo.DeleteBranchOnMerge {
		return okRow("repository", "delete-branch-on-merge", current, deleteBranchCanon)
	}

	return gapRow("repository", "delete-branch-on-merge", current, deleteBranchCanon,
		repoEditFix(repo.FullName, "--delete-branch-on-merge"))
}

// descriptionRow quotes none of the description: it is text anyone with
// write access to the repository chose, and the row only needs to know it
// is there.
func descriptionRow(repo Repository) Row {
	if strings.TrimSpace(repo.Description) != "" {
		return okRow("repository", "description", "description: set", descriptionCanon)
	}

	return gapRow("repository", "description", "description: empty", descriptionCanon,
		repoEditFix(repo.FullName, descriptionArg))
}

// repoEditFix names the repository the API reported, so the command the user
// approves carries its target instead of leaving it to gh's base-repository
// resolution, which in a clone with several remotes may pick another. With no
// name (the lookup failed), gh reads it from the checkout's remote.
func repoEditFix(fullName, flag string) string {
	if fullName == "" {
		return "gh repo edit " + flag
	}

	return "gh repo edit " + fullName + " " + flag
}

// Repository implements [RemoteLookup] against the GitHub API.
func (l ghRemoteLookup) Repository(ctx context.Context, dir string) (Repository, error) {
	slug, err := originSlug(ctx, dir)
	if err != nil {
		return Repository{}, err
	}

	var repo Repository
	if err := l.api(ctx, dir, &repo, "repos/"+slug); err != nil {
		return Repository{}, err
	}

	return repo, nil
}

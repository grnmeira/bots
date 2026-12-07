package postgres

import (
	"context"

	"istio.io/bots/policybot/pkg/storage"
)

func (s *store) ReadOrg(ctx context.Context, orgLogin string) (*storage.Org, error) {
	return readOne[storage.Org](ctx, s.db, "Orgs", "OrgLogin = $1", orgLogin)
}

func (s *store) ReadRepo(ctx context.Context, orgLogin string, repoName string) (*storage.Repo, error) {
	return readOne[storage.Repo](ctx, s.db, "Repos", "OrgLogin = $1 AND RepoName = $2", orgLogin, repoName)
}

func (s *store) ReadIssue(ctx context.Context, orgLogin string, repoName string, number int) (*storage.Issue, error) {
	return readOne[storage.Issue](ctx, s.db, "Issues", "OrgLogin = $1 AND RepoName = $2 AND IssueNumber = $3", orgLogin, repoName, number)
}

func (s *store) ReadIssueComment(ctx context.Context, orgLogin string, repoName string, issueNumber int, issueCommentID int) (*storage.IssueComment, error) {
	return readOne[storage.IssueComment](ctx, s.db, "IssueComments", "OrgLogin = $1 AND RepoName = $2 AND IssueNumber = $3 AND IssueCommentID = $4", orgLogin, repoName, issueNumber, issueCommentID)
}

func (s *store) ReadLabel(ctx context.Context, orgLogin string, repoName string, labelName string) (*storage.Label, error) {
	return readOne[storage.Label](ctx, s.db, "Labels", "OrgLogin = $1 AND RepoName = $2 AND LabelName = $3", orgLogin, repoName, labelName)
}

func (s *store) ReadUser(ctx context.Context, userLogin string) (*storage.User, error) {
	return readOne[storage.User](ctx, s.db, "Users", "UserLogin = $1", userLogin)
}

func (s *store) ReadPullRequest(ctx context.Context, orgLogin string, repoName string, prNumber int) (*storage.PullRequest, error) {
	return readOne[storage.PullRequest](ctx, s.db, "PullRequests", "OrgLogin = $1 AND RepoName = $2 AND PullRequestNumber = $3", orgLogin, repoName, prNumber)
}

func (s *store) ReadPullRequestReviewComment(ctx context.Context, orgLogin string, repoName string, prNumber int, prCommentID int) (*storage.PullRequestReviewComment, error) {
	return readOne[storage.PullRequestReviewComment](ctx, s.db, "PullRequestReviewComments", "OrgLogin = $1 AND RepoName = $2 AND PullRequestNumber = $3 AND PullRequestReviewCommentID = $4", orgLogin, repoName, prNumber, prCommentID)
}

func (s *store) ReadPullRequestReview(ctx context.Context, orgLogin string, repoName string, prNumber int, prReviewID int) (*storage.PullRequestReview, error) {
	return readOne[storage.PullRequestReview](ctx, s.db, "PullRequestReviews", "OrgLogin = $1 AND RepoName = $2 AND PullRequestNumber = $3 AND PullRequestReviewID = $4", orgLogin, repoName, prNumber, prReviewID)
}

func (s *store) ReadBotActivity(ctx context.Context, orgLogin string, repoName string) (*storage.BotActivity, error) {
	return readOne[storage.BotActivity](ctx, s.db, "BotActivity", "OrgLogin = $1 AND RepoName = $2", orgLogin, repoName)
}

func (s *store) ReadMaintainer(ctx context.Context, orgLogin string, userLogin string) (*storage.Maintainer, error) {
	return readOne[storage.Maintainer](ctx, s.db, "Maintainers", "OrgLogin = $1 AND UserLogin = $2", orgLogin, userLogin)
}

func (s *store) ReadMember(ctx context.Context, orgLogin string, userLogin string) (*storage.Member, error) {
	return readOne[storage.Member](ctx, s.db, "Members", "OrgLogin = $1 AND UserLogin = $2", orgLogin, userLogin)
}

func (s *store) ReadTestResult(ctx context.Context, orgLogin string, repoName string, testName string, pullRequestNumber int64, runNumber int64) (*storage.TestResult, error) {
	return readOne[storage.TestResult](ctx, s.db, "TestResults", "OrgLogin = $1 AND RepoName = $2 AND TestName = $3 AND PullRequestNumber = $4 AND RunNumber = $5 ORDER BY Done DESC LIMIT 1", orgLogin, repoName, testName, pullRequestNumber, runNumber)
}

func (s *store) ReadMonitorStatus(ctx context.Context, testID, monitorName string) (*storage.Monitor, error) {
	return readOne[storage.Monitor](ctx, s.db, "MonitorStatus", "TestID = $1 AND MonitorName = $2", testID, monitorName)
}

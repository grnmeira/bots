package postgres

import (
	"context"

	"istio.io/bots/policybot/pkg/storage"
)

func (s *store) WriteOrgs(ctx context.Context, records []*storage.Org) error {
	return writeRows(ctx, s.db, "Orgs", "OrgLogin", records, false)
}

func (s *store) WriteRepos(ctx context.Context, records []*storage.Repo) error {
	return writeRows(ctx, s.db, "Repos", "OrgLogin, RepoName", records, false)
}

func (s *store) WriteRepoComments(ctx context.Context, records []*storage.RepoComment) error {
	return writeRows(ctx, s.db, "RepoComments", "OrgLogin, RepoName, CommentID", records, false)
}

func (s *store) WriteIssues(ctx context.Context, records []*storage.Issue) error {
	return writeRows(ctx, s.db, "Issues", "OrgLogin, RepoName, IssueNumber", records, false)
}

func (s *store) WriteIssueComments(ctx context.Context, records []*storage.IssueComment) error {
	return writeRows(ctx, s.db, "IssueComments", "OrgLogin, RepoName, IssueNumber, IssueCommentID", records, false)
}

func (s *store) WritePullRequests(ctx context.Context, records []*storage.PullRequest) error {
	return writeRows(ctx, s.db, "PullRequests", "OrgLogin, RepoName, PullRequestNumber", records, false)
}

func (s *store) WritePullRequestReviewComments(ctx context.Context, records []*storage.PullRequestReviewComment) error {
	return writeRows(ctx, s.db, "PullRequestReviewComments", "OrgLogin, RepoName, PullRequestNumber, PullRequestReviewCommentID", records, false)
}

func (s *store) WritePullRequestReviews(ctx context.Context, records []*storage.PullRequestReview) error {
	return writeRows(ctx, s.db, "PullRequestReviews", "OrgLogin, RepoName, PullRequestNumber, PullRequestReviewID", records, false)
}

func (s *store) WriteUsers(ctx context.Context, records []*storage.User) error {
	return writeRows(ctx, s.db, "Users", "UserLogin", records, false)
}

func (s *store) WriteLabels(ctx context.Context, records []*storage.Label) error {
	return writeRows(ctx, s.db, "Labels", "OrgLogin, RepoName, LabelName", records, false)
}

func (s *store) WriteAllMembers(ctx context.Context, records []*storage.Member) error {
	return writeRows(ctx, s.db, "Members", "OrgLogin, UserLogin", records, true)
}

func (s *store) WriteAllMaintainers(ctx context.Context, records []*storage.Maintainer) error {
	return writeRows(ctx, s.db, "Maintainers", "OrgLogin, UserLogin", records, true)
}

func (s *store) WriteBotActivities(ctx context.Context, records []*storage.BotActivity) error {
	return writeRows(ctx, s.db, "BotActivity", "OrgLogin, RepoName", records, false)
}

func (s *store) WriteTestResults(ctx context.Context, records []*storage.TestResult) error {
	return writeRows(ctx, s.db, "TestResults", "OrgLogin, RepoName, TestName, PullRequestNumber, RunNumber, Done", records, false)
}

func (s *store) WritePostSumbitTestResults(ctx context.Context, records []*storage.PostSubmitTestResult) error {
	return writeRows(ctx, s.db, "PostSubmitTestResults", "OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done", records, false)
}

func (s *store) WriteSuiteOutcome(ctx context.Context, records []*storage.SuiteOutcome) error {
	return writeRows(ctx, s.db, "SuiteOutcomes", "OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName", records, false)
}

func (s *store) WriteTestOutcome(ctx context.Context, records []*storage.TestOutcome) error {
	return writeRows(ctx, s.db, "TestOutcomes", "OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName, TestOutcomeName", records, false)
}

func (s *store) WriteFeatureLabel(ctx context.Context, records []*storage.FeatureLabel) error {
	return writeRows(ctx, s.db, "FeatureLabels", "OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName, TestOutcomeName", records, false)
}

func (s *store) WriteIssueEvents(ctx context.Context, records []*storage.IssueEvent) error {
	return writeRows(ctx, s.db, "IssueEvents", "OrgLogin, RepoName, CreatedAt", records, false)
}

func (s *store) WriteIssueCommentEvents(ctx context.Context, records []*storage.IssueCommentEvent) error {
	return writeRows(ctx, s.db, "IssueCommentEvents", "OrgLogin, RepoName, IssueNumber, IssueCommentID, CreatedAt", records, false)
}

func (s *store) WritePullRequestEvents(ctx context.Context, records []*storage.PullRequestEvent) error {
	return writeRows(ctx, s.db, "PullRequestEvents", "OrgLogin, RepoName, PullRequestNumber, CreatedAt", records, false)
}

func (s *store) WritePullRequestReviewCommentEvents(ctx context.Context, records []*storage.PullRequestReviewCommentEvent) error {
	return writeRows(ctx, s.db, "PullRequestReviewCommentEvents", "OrgLogin, RepoName, PullRequestNumber, PullRequestReviewCommentID, CreatedAt", records, false)
}

func (s *store) WritePullRequestReviewEvents(ctx context.Context, records []*storage.PullRequestReviewEvent) error {
	return writeRows(ctx, s.db, "PullRequestReviewEvents", "OrgLogin, RepoName, PullRequestNumber, PullRequestReviewID, CreatedAt", records, false)
}

func (s *store) WriteRepoCommentEvents(ctx context.Context, records []*storage.RepoCommentEvent) error {
	return writeRows(ctx, s.db, "RepoCommentEvents", "OrgLogin, RepoName, RepoCommentID, CreatedAt", records, false)
}

func (s *store) WriteCoverageData(ctx context.Context, records []*storage.CoverageData) error {
	return writeRows(ctx, s.db, "CoverageData", "OrgLogin, RepoName, BranchName, PackageName, Sha, TestName", records, false)
}

func (s *store) WriteAllUserAffiliations(ctx context.Context, records []*storage.UserAffiliation) error {
	return writeRows(ctx, s.db, "UserAffiliation", "UserLogin, Counter", records, true)
}

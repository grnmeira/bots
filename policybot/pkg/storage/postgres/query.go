package postgres

import (
	"context"
	"encoding/hex"

	"istio.io/bots/policybot/pkg/storage"
)

const byRepo = " WHERE OrgLogin = $1 AND RepoName = $2"

func (s *store) QueryMembersByOrg(ctx context.Context, org string, cb func(*storage.Member) error) error {
	return selectRows(ctx, s.db, "Members WHERE OrgLogin = $1", cb, org)
}

func (s *store) QueryMaintainersByOrg(ctx context.Context, org string, cb func(*storage.Maintainer) error) error {
	return selectRows(ctx, s.db, "Maintainers WHERE OrgLogin = $1", cb, org)
}

func (s *store) QueryAllUsers(ctx context.Context, cb func(*storage.User) error) error {
	return selectRows(ctx, s.db, "Users", cb)
}

func (s *store) QueryAllUserAffiliations(ctx context.Context, cb func(*storage.UserAffiliation) error) error {
	return selectRows(ctx, s.db, "UserAffiliation", cb)
}

func (s *store) QueryMonitorStatus(ctx context.Context, cb func(*storage.Monitor) error) error {
	return selectRows(ctx, s.db, "MonitorStatus", cb)
}

func (s *store) QueryReleaseQualTestMetadata(ctx context.Context, cb func(*storage.ReleaseQualTestMetadata) error) error {
	return selectRows(ctx, s.db, "ReleaseQualTestMetadata", cb)
}

func (s *store) QueryPullRequestsByUser(ctx context.Context, org, repo, user string, cb func(*storage.PullRequest) error) error {
	return selectRows(ctx, s.db, "PullRequests"+byRepo+" AND Author = $3", cb, org, repo, user)
}

func (s *store) QueryIssues(ctx context.Context, org string, cb func(*storage.Issue) error) error {
	return selectRows(ctx, s.db, "Issues WHERE OrgLogin = $1", cb, org)
}

func (s *store) QueryOpenIssues(ctx context.Context, org string, cb func(*storage.Issue) error) error {
	return selectRows(ctx, s.db, "Issues WHERE OrgLogin = $1 AND State = 'open'", cb, org)
}

func (s *store) QueryIssuesByRepo(ctx context.Context, org, repo string, cb func(*storage.Issue) error) error {
	return selectRows(ctx, s.db, "Issues"+byRepo, cb, org, repo)
}

func (s *store) QueryOpenIssuesByRepo(ctx context.Context, org, repo string, cb func(*storage.Issue) error) error {
	return selectRows(ctx, s.db, "Issues"+byRepo+" AND State = 'open'", cb, org, repo)
}

func (s *store) QueryTestFlakeIssues(ctx context.Context, org, repo string, inactiveDays, createdDays int) ([]*storage.Issue, error) {
	var out []*storage.Issue
	err := selectRows(ctx, s.db, "Issues"+byRepo+` AND state = 'open' AND (title ~ 'flak[ey]' OR body ~ 'flake[ey]')
		AND trunc(extract(epoch FROM (now() - UpdatedAt))/86400) > $3
		AND trunc(extract(epoch FROM (now() - CreatedAt))/86400) < $4`, func(i *storage.Issue) error {
		out = append(out, i)
		return nil
	}, org, repo, inactiveDays, createdDays)
	return out, err
}

func (s *store) QueryAllTestResults(ctx context.Context, org, repo string, cb func(*storage.TestResult) error) error {
	return selectRows(ctx, s.db, "TestResults"+byRepo, cb, org, repo)
}

func (s *store) QueryTestResultByTestName(ctx context.Context, org, repo, name string, cb func(*storage.TestResult) error) error {
	return selectRows(ctx, s.db, "TestResults"+byRepo+" AND TestName = $3", cb, org, repo, name)
}

func (s *store) QueryTestResultByPrNumber(ctx context.Context, org, repo string, pr int64, cb func(*storage.TestResult) error) error {
	return selectRows(ctx, s.db, "TestResults"+byRepo+" AND PullRequestNumber = $3", cb, org, repo, pr)
}

func (s *store) QueryTestResultByUndone(ctx context.Context, org, repo string, cb func(*storage.TestResult) error) error {
	return selectRows(ctx, s.db, "TestResults"+byRepo+" AND NOT Done", cb, org, repo)
}

func (s *store) QueryTestResultByDone(ctx context.Context, org, repo string, cb func(*storage.TestResult) error) error {
	return selectRows(ctx, s.db, "TestResults"+byRepo+" AND FinishTime IS NOT NULL", cb, org, repo)
}

func (s *store) QueryPostSubmitTestResultByDone(ctx context.Context, org, repo string, cb func(*storage.PostSubmitTestResult) error) error {
	return selectRows(ctx, s.db, "PostSubmitTestResults"+byRepo+" AND FinishTime IS NOT NULL", cb, org, repo)
}

func (s *store) QueryTestResultsBySHA(ctx context.Context, org, repo, sha string, cb func(*storage.TestResult) error) error {
	// GitHub supplies a hex SHA; Prow stores the decoded commit bytes.
	digest, err := hex.DecodeString(sha)
	if err != nil {
		return err
	}
	return selectRows(ctx, s.db, "TestResults"+byRepo+" AND Sha = $3", cb, org, repo, digest)
}

func (s *store) QueryCoverageDataBySHA(ctx context.Context, org, repo, sha string, cb func(*storage.CoverageData) error) error {
	return selectRows(ctx, s.db, "CoverageData"+byRepo+" AND Sha = $3", cb, org, repo, sha)
}

func (s *store) QueryLatestBaseSha(ctx context.Context) (*storage.LatestBaseShaSummary, error) {
	var summary storage.LatestBaseShaSummary
	err := query(ctx, s.db, `SELECT BaseSha, MAX(FinishTime), COUNT(TestOutcomes.TestOutcomeName)
		FROM PostSubmitTestResults LEFT JOIN TestOutcomes USING (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done)
		WHERE RepoName='istio' GROUP BY BaseSha ORDER BY MAX(FinishTime) DESC NULLS LAST LIMIT 100`,
		func(r *storage.LatestBaseSha) error {
			summary.LatestBaseSha = append(summary.LatestBaseSha, *r)
			return nil
		})
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

func (s *store) QueryAllBaseSha(ctx context.Context) ([]string, error) {
	var shas []string
	err := query(ctx, s.db, `SELECT DISTINCT BaseSha FROM PostSubmitTestResults LIMIT 50000`, func(r *storage.BaseSha) error {
		shas = append(shas, r.BaseSha)
		return nil
	})
	return shas, err
}

const postSubmitJoins = ` FROM PostSubmitTestResults
	JOIN SuiteOutcomes USING (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done)
	JOIN TestOutcomes USING (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName)
	JOIN FeatureLabels USING (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName, TestOutcomeName)
	WHERE BaseSha = $1 AND RepoName = 'istio'`

func (s *store) QueryPostSubmitTestEnvLabel(ctx context.Context, base string, cb func(*storage.PostSubmitTestEnvLabel) error) error {
	return query(ctx, s.db, "SELECT Environment, Label"+postSubmitJoins, cb, base)
}

func (s *store) QueryTestNameByEnvLabel(ctx context.Context, base, env, label string) ([]*storage.TestNameByEnvLabel, error) {
	var names []*storage.TestNameByEnvLabel
	err := query(ctx, s.db, "SELECT TestOutcomeName, RunNumber, TestName"+postSubmitJoins+" AND Environment = $2 AND Label LIKE $3 || '%'",
		func(r *storage.TestNameByEnvLabel) error {
			names = append(names, r)
			return nil
		}, base, env, label)
	return names, err
}

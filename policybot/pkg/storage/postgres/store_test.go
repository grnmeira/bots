package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"

	"istio.io/bots/policybot/pkg/storage"
)

const org, repo = "org's name", "istio"

func requireOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func openTestStore(t *testing.T) (*store, context.Context) {
	t.Helper()
	dsn := os.Getenv("POLICYBOT_POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("set POLICYBOT_POSTGRES_TEST_DSN to run PostgreSQL integration tests")
	}
	ctx := t.Context()
	db, err := sql.Open("postgres", dsn)
	requireOK(t, err)
	t.Cleanup(func() { requireOK(t, db.Close()) })
	name := "policybot_test_" + strings.ToLower(rand.Text())
	_, err = db.ExecContext(ctx, "CREATE SCHEMA "+pq.QuoteIdentifier(name))
	requireOK(t, err)
	t.Cleanup(func() {
		_, err := db.Exec("DROP SCHEMA " + pq.QuoteIdentifier(name) + " CASCADE")
		requireOK(t, err)
	})
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		u, err := url.Parse(dsn)
		requireOK(t, err)
		q := u.Query()
		q.Set("search_path", name)
		u.RawQuery = q.Encode()
		dsn = u.String()
	} else {
		dsn += " search_path=" + name
	}
	st, err := NewStore(ctx, dsn)
	requireOK(t, err)
	t.Cleanup(func() { requireOK(t, st.Close()) })
	requireOK(t, st.WriteOrgs(ctx, []*storage.Org{{OrgLogin: org}}))
	requireOK(t, st.WriteRepos(ctx, []*storage.Repo{{OrgLogin: org, RepoName: repo}}))
	return st.(*store), ctx
}

func TestRecordRoundTripAndSnapshots(t *testing.T) {
	s, ctx := openTestStore(t)
	i := &storage.Issue{OrgLogin: org, RepoName: repo, IssueNumber: 7, State: "open", Labels: []string{`a,b`, `a"b`, `a\b`}, Assignees: []string{}}
	requireOK(t, s.WriteIssues(ctx, []*storage.Issue{i}))
	i.Title = "updated"
	requireOK(t, s.WriteIssues(ctx, []*storage.Issue{i}))
	got, err := s.ReadIssue(ctx, org, repo, 7)
	requireOK(t, err)
	if !reflect.DeepEqual(got, i) {
		t.Fatalf("read issue: got %+v; want %+v", got, i)
	}
	missing, err := s.ReadIssue(ctx, org, repo, 42)
	requireOK(t, err)
	if missing != nil {
		t.Fatalf("missing issue returned %+v", missing)
	}
	stop := errors.New("stop")
	if err := s.QueryOpenIssuesByRepo(ctx, org, repo, func(*storage.Issue) error { return stop }); !errors.Is(err, stop) {
		t.Fatalf("callback error = %v", err)
	}
	a := &storage.Member{OrgLogin: org, UserLogin: "a"}
	b := &storage.Member{OrgLogin: org, UserLogin: "b"}
	requireOK(t, s.WriteAllMembers(ctx, []*storage.Member{a}))
	if err := s.WriteAllMembers(ctx, []*storage.Member{b, b}); err == nil {
		t.Fatal("duplicate snapshot keys accepted")
	}
	member, err := s.ReadMember(ctx, org, "a")
	requireOK(t, err)
	if member == nil {
		t.Fatal("failed snapshot replaced the previous one")
	}
	requireOK(t, s.WriteAllMembers(ctx, nil))
	member, err = s.ReadMember(ctx, org, "a")
	requireOK(t, err)
	if member != nil {
		t.Fatal("empty snapshot did not clear members")
	}
}

func TestConcurrentCursor(t *testing.T) {
	s, ctx := openTestStore(t)
	stop := errors.New("stop")
	if err := s.UpdateBotActivity(ctx, org, repo, func(*storage.BotActivity) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	r, err := s.ReadBotActivity(ctx, org, repo)
	requireOK(t, err)
	if r != nil {
		t.Fatal("failed callback created a cursor")
	}
	const n = 8
	errs := make(chan error, n)
	for range n {
		go func() {
			errs <- s.UpdateBotActivity(ctx, org, repo, func(r *storage.BotActivity) error {
				r.LastIssueSyncStart = r.LastIssueSyncStart.Add(time.Hour)
				return nil
			})
		}()
	}
	for range n {
		requireOK(t, <-errs)
	}
	r, err = s.ReadBotActivity(ctx, org, repo)
	requireOK(t, err)
	if r == nil || !r.LastIssueSyncStart.Equal(time.Time{}.Add(n*time.Hour)) {
		t.Fatalf("concurrent cursor increments lost: %+v", r)
	}
}

func TestRunQueriesAndFlakes(t *testing.T) {
	s, ctx := openTestStore(t)
	a := storage.TestResult{OrgLogin: org, RepoName: repo, PullRequestNumber: 1, TestName: "unit", RunNumber: 2, Sha: []byte{0xab, 0x00, 0xff}}
	b := a
	b.FinishTime = time.Now().UTC().Truncate(time.Microsecond)
	b.Done, b.HasArtifacts = true, true
	c := b
	c.RunNumber, c.TestPassed = 3, true
	requireOK(t, s.WriteTestResults(ctx, []*storage.TestResult{&a, &b, &c}))
	got, err := s.ReadTestResult(ctx, org, repo, "unit", 1, 2)
	requireOK(t, err)
	if got == nil || !got.Done || !reflect.DeepEqual(got.Sha, b.Sha) {
		t.Fatalf("read completed run = %+v", got)
	}
	count := 0
	add := func(*storage.TestResult) error { count++; return nil }
	requireOK(t, s.QueryTestResultsBySHA(ctx, org, repo, "ab00ff", add))
	if count != 3 {
		t.Fatalf("SHA matched %d rows", count)
	}
	count = 0
	requireOK(t, s.QueryTestResultByDone(ctx, org, repo, add))
	if count != 2 {
		t.Fatalf("finished query returned %d rows", count)
	}
	for _, want := range []int{1, 0} {
		got, err := s.UpdateFlakeCache(ctx)
		requireOK(t, err)
		if got != want {
			t.Fatalf("cached %d flakes, want %d", got, want)
		}
	}
}

func TestPostSubmitAndMonitorQueries(t *testing.T) {
	s, ctx := openTestStore(t)
	const base = "base'sha"
	requireOK(t, s.WritePostSumbitTestResults(ctx, []*storage.PostSubmitTestResult{{OrgLogin: org, RepoName: repo, BaseSha: base, TestName: "job", Done: true}}))
	requireOK(t, s.WriteSuiteOutcome(ctx, []*storage.SuiteOutcome{{OrgLogin: org, RepoName: repo, BaseSha: base, TestName: "job", Done: true, SuiteName: "suite", Environment: "env"}}))
	requireOK(t, s.WriteTestOutcome(ctx, []*storage.TestOutcome{{OrgLogin: org, RepoName: repo, BaseSha: base, TestName: "job", Done: true, SuiteName: "suite", TestOutcomeName: "case"}}))
	requireOK(t, s.WriteFeatureLabel(ctx, []*storage.FeatureLabel{{OrgLogin: org, RepoName: repo, BaseSha: base, TestName: "job", Done: true, SuiteName: "suite", TestOutcomeName: "case", Label: "feature.a"}}))
	results, err := s.QueryTestNameByEnvLabel(ctx, base, "env", "feature.")
	requireOK(t, err)
	if len(results) != 1 || results[0].TestOutcomeName != "case" {
		t.Fatalf("unexpected test names: %+v", results)
	}
	summary, err := s.QueryLatestBaseSha(ctx)
	requireOK(t, err)
	if len(summary.LatestBaseSha) != 1 || summary.LatestBaseSha[0].NumberofTest != 1 || !summary.LatestBaseSha[0].LastFinishTime.IsZero() {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO MonitorStatus (TestID, MonitorName, Status, UpdatedTime, ClusterName, IsActive)
		VALUES ('test', 'monitor', 'healthy', now(), '', false)`)
	requireOK(t, err)
	m, err := s.ReadMonitorStatus(ctx, "test", "monitor")
	requireOK(t, err)
	if m == nil || m.ProjectID.Valid || !m.ClusterName.Valid || m.IsActive == nil || *m.IsActive || m.LastFiredTime.Valid || m.FiredTimes.Valid {
		t.Fatalf("nullable monitor: %+v", m)
	}
}

func TestActivityQueries(t *testing.T) {
	s, ctx := openTestStore(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	m := &storage.Member{OrgLogin: org, UserLogin: "actor"}
	requireOK(t, s.WriteAllMembers(ctx, []*storage.Member{m}))
	requireOK(t, s.WritePullRequests(ctx, []*storage.PullRequest{{OrgLogin: org, RepoName: repo, PullRequestNumber: 7,
		Author: "actor", MergedAt: now, Files: []string{"src/file.go"}}}))
	requireOK(t, s.WriteIssueEvents(ctx, []*storage.IssueEvent{
		{OrgLogin: org, RepoName: repo, IssueNumber: 7, Actor: "actor", Action: "closed", CreatedAt: now},
		{OrgLogin: org, RepoName: repo, IssueNumber: 7, Actor: "outsider", Action: "reopened", CreatedAt: now.Add(time.Hour)},
	}))
	reviewed := now.Add(time.Minute)
	requireOK(t, s.WritePullRequestReviewEvents(ctx, []*storage.PullRequestReviewEvent{
		{OrgLogin: org, RepoName: repo, PullRequestNumber: 7, Actor: "actor", CreatedAt: reviewed},
	}))
	member, err := s.QueryMemberActivity(ctx, m, []string{repo, "other"})
	requireOK(t, err)
	if len(member.Repos) != 1 || member.Repos[repo].LastIssueClosed.Number != 7 || !member.LastActivity.Equal(reviewed) {
		t.Fatalf("member activity = %+v", member)
	}
	maintainer, err := s.QueryMaintainerActivity(ctx, &storage.Maintainer{OrgLogin: org, UserLogin: "actor", Paths: []string{repo + "/src/", repo + "/doc/"}})
	requireOK(t, err)
	paths := maintainer.Repos[repo].Paths
	if !paths["src/"].LastPullRequestReviewed.Time.Equal(reviewed) || paths["src/"].LastPullRequestSubmitted.Number != 7 || paths["doc/"].LastPullRequestSubmitted.Number != 0 {
		t.Fatalf("path activity = %+v", paths)
	}
	last, err := s.GetLatestIssueMemberActivity(ctx, org, repo, 7)
	requireOK(t, err)
	if !last.Equal(now) {
		t.Fatalf("latest issue activity = %v", last)
	}
	last, err = s.GetLatestIssueMemberComment(ctx, org, repo, 7)
	requireOK(t, err)
	if !last.Equal(reviewed) {
		t.Fatalf("latest member comment = %v", last)
	}
}

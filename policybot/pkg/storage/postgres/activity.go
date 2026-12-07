package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"

	"istio.io/bots/policybot/pkg/storage"
)

func track(info *storage.ActivityInfo, t time.Time) {
	if t.After(info.LastActivity) {
		info.LastActivity = t
	}
}

const byActor = byRepo + " AND Actor = $3"

const issueActivity = `
	SELECT 'commented' AS kind, CreatedAt, IssueNumber AS num FROM IssueCommentEvents` + byActor + ` AND Action IN ('created','edited')
	UNION ALL SELECT 'closed', CreatedAt, IssueNumber FROM IssueEvents` + byActor + ` AND Action = 'closed'
	UNION ALL SELECT 'triaged', CreatedAt, IssueNumber FROM IssueEvents` + byActor + ` AND Action IN
		('labeled','unlabeled','unlabaled','milestoned','unmilestoned','assigned','unassigned')`

const prActivity = `
	UNION ALL SELECT 'submitted', CreatedAt, PullRequestNumber FROM PullRequestEvents` + byActor + ` AND Action = 'closed'
	UNION ALL SELECT 'reviewed', CreatedAt, PullRequestNumber FROM PullRequestReviewEvents` + byActor + `
	UNION ALL SELECT 'reviewed', CreatedAt, PullRequestNumber FROM PullRequestReviewCommentEvents` + byActor

func (s *store) repoActivity(ctx context.Context, org, repo, user string, member bool,
	info *storage.ActivityInfo, ri *storage.RepoActivityInfo,
) (bool, error) {
	events := issueActivity
	if member {
		events += prActivity
	}
	found := false
	err := query(ctx, s.db, "SELECT DISTINCT ON (kind) kind, CreatedAt, num FROM ("+events+") AS events ORDER BY kind, CreatedAt DESC, num DESC",
		func(r *struct {
			Kind   string
			Time   time.Time
			Number int64
		}) error {
			entry := storage.TimedEntry{Time: r.Time, Number: r.Number}
			switch r.Kind {
			case "commented":
				ri.LastIssueCommented = entry
			case "closed":
				ri.LastIssueClosed = entry
			case "triaged":
				ri.LastIssueTriaged = entry
			case "submitted", "reviewed":
				p := ri.Paths["/"]
				if r.Kind == "submitted" {
					p.LastPullRequestSubmitted = entry
				} else {
					p.LastPullRequestReviewed = entry
				}
				ri.Paths["/"] = p
			}
			track(info, r.Time)
			found = true
			return nil
		}, org, repo, user)
	return found, err
}

func (s *store) QueryMemberActivity(ctx context.Context, m *storage.Member, repos []string) (*storage.ActivityInfo, error) {
	info := &storage.ActivityInfo{Repos: make(map[string]*storage.RepoActivityInfo)}
	for _, repo := range repos {
		ri := &storage.RepoActivityInfo{Paths: map[string]storage.RepoPathActivityInfo{"/": {}}}
		found, err := s.repoActivity(ctx, m.OrgLogin, repo, m.UserLogin, true, info, ri)
		if err != nil {
			return nil, err
		}
		if found {
			info.Repos[repo] = ri
		}
	}
	return info, nil
}

const pathActivity = `
	WITH activity AS (
		SELECT 'submitted' AS kind, PullRequestNumber, MergedAt AS ts, Files FROM PullRequests` + byRepo + ` AND Author = $3
		UNION ALL
		SELECT 'reviewed', e.PullRequestNumber, e.CreatedAt, p.Files FROM (
			SELECT OrgLogin, RepoName, PullRequestNumber, CreatedAt FROM PullRequestReviewEvents` + byActor + `
			UNION ALL
			SELECT OrgLogin, RepoName, PullRequestNumber, CreatedAt FROM PullRequestReviewCommentEvents` + byActor + `
		) e JOIN PullRequests p USING (OrgLogin, RepoName, PullRequestNumber)
	)
	SELECT DISTINCT ON (path, kind) path, kind, ts, PullRequestNumber
	FROM activity CROSS JOIN unnest($4::text[]) AS path
	WHERE EXISTS (SELECT 1 FROM unnest(Files) AS file WHERE starts_with(file, path))
	ORDER BY path, kind, ts DESC, PullRequestNumber DESC`

func (s *store) QueryMaintainerActivity(ctx context.Context, m *storage.Maintainer) (*storage.ActivityInfo, error) {
	info := &storage.ActivityInfo{Repos: make(map[string]*storage.RepoActivityInfo)}
	for _, mp := range m.Paths {
		repo, path, ok := strings.Cut(mp, "/")
		if !ok {
			return nil, fmt.Errorf("invalid maintainer path %q: expected repo/path", mp)
		}
		ri := info.Repos[repo]
		if ri == nil {
			ri = &storage.RepoActivityInfo{Paths: make(map[string]storage.RepoPathActivityInfo)}
			info.Repos[repo] = ri
		}
		ri.Paths[path] = storage.RepoPathActivityInfo{}
	}
	for repo, ri := range info.Repos {
		if _, err := s.repoActivity(ctx, m.OrgLogin, repo, m.UserLogin, false, info, ri); err != nil {
			return nil, err
		}
		var paths []string
		for p := range ri.Paths {
			paths = append(paths, p)
		}
		err := query(ctx, s.db, pathActivity, func(r *struct {
			Path   string
			Kind   string
			Time   time.Time
			Number int64
		}) error {
			entry := storage.TimedEntry{Time: r.Time, Number: r.Number}
			p := ri.Paths[r.Path]
			if r.Kind == "submitted" {
				p.LastPullRequestSubmitted = entry
			} else {
				p.LastPullRequestReviewed = entry
			}
			ri.Paths[r.Path] = p
			track(info, r.Time)
			return nil
		}, m.OrgLogin, repo, m.UserLogin, pq.Array(paths))
		if err != nil {
			return nil, err
		}
	}
	return info, nil
}

const issueEventFilter = byRepo + " AND IssueNumber = $3"
const prEventFilter = byRepo + " AND PullRequestNumber = $3"

func (s *store) latestMemberEvent(ctx context.Context, org, repo string, number int, commentsOnly bool) (time.Time, error) {
	q := `SELECT CreatedAt, Actor FROM IssueCommentEvents` + issueEventFilter + `
		UNION ALL SELECT CreatedAt, Actor FROM IssueEvents` + issueEventFilter
	if commentsOnly {
		q += ` AND Action = 'reopened'
			UNION ALL SELECT CreatedAt, Actor FROM PullRequestEvents` + prEventFilter + ` AND Action = 'reopened'
			UNION ALL SELECT CreatedAt, Actor FROM PullRequestReviewEvents` + prEventFilter + `
			UNION ALL SELECT CreatedAt, Actor FROM PullRequestReviewCommentEvents` + prEventFilter
	}
	var last sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT MAX(CreatedAt) FROM (`+q+`) AS events
		JOIN Members ON Members.OrgLogin = $1 AND Members.UserLogin = events.Actor`, org, repo, number).Scan(&last)
	return last.Time, err
}

func (s *store) GetLatestIssueMemberActivity(ctx context.Context, org, repo string, number int) (time.Time, error) {
	return s.latestMemberEvent(ctx, org, repo, number, false)
}

func (s *store) GetLatestIssueMemberComment(ctx context.Context, org, repo string, number int) (time.Time, error) {
	return s.latestMemberEvent(ctx, org, repo, number, true)
}

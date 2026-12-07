package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"istio.io/bots/policybot/pkg/storage"
)

func (s *store) UpdateBotActivity(ctx context.Context, org, repo string, cb func(*storage.BotActivity) error) error {
	return transact(ctx, s.db, func(tx *sql.Tx) error {
		// Inserting the initial row before locking also serializes concurrent
		// callbacks when the cursor does not exist yet. A failed callback rolls
		// back the insert along with any subsequent changes.
		initial := storage.BotActivity{OrgLogin: org, RepoName: repo}
		const key = "OrgLogin, RepoName"
		if _, err := tx.ExecContext(ctx, insertSQL[storage.BotActivity]("BotActivity", key, true)+" ON CONFLICT DO NOTHING", values(&initial)...); err != nil {
			return err
		}
		r, err := readOne[storage.BotActivity](ctx, tx, "BotActivity", "OrgLogin = $1 AND RepoName = $2 FOR UPDATE", org, repo)
		if err != nil {
			return err
		}
		if r == nil {
			return fmt.Errorf("missing bot activity for %s/%s", org, repo)
		}
		if err := cb(r); err != nil {
			return err
		}
		if r.OrgLogin != org || r.RepoName != repo {
			return fmt.Errorf("bot activity callback changed primary key")
		}
		_, err = tx.ExecContext(ctx, insertSQL[storage.BotActivity]("BotActivity", key, false), values(r)...)
		return err
	})
}

func (s *store) UpdateFlakeCache(ctx context.Context) (int, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO ConfirmedFlakes (OrgLogin, RepoName, TestName, PullRequestNumber, RunNumber, Done, PassingRunNumber)
		SELECT DISTINCT f.OrgLogin, f.RepoName, f.TestName, f.PullRequestNumber, f.RunNumber, f.Done, p.RunNumber
		FROM TestResults f JOIN TestResults p USING (OrgLogin, RepoName, PullRequestNumber, TestName, Sha)
		WHERE p.RunNumber <> f.RunNumber AND p.TestPassed AND NOT f.TestPassed
		  AND f.FinishTime > TIMESTAMPTZ '2010-01-01 00:00:00+00'
		  AND NOT f.CloneFailed AND f.Result <> 'ABORTED' AND f.HasArtifacts
		  AND NOT EXISTS (
			SELECT 1 FROM ConfirmedFlakes c WHERE
			(c.OrgLogin, c.RepoName, c.TestName, c.PullRequestNumber, c.RunNumber) =
			(f.OrgLogin, f.RepoName, f.TestName, f.PullRequestNumber, f.RunNumber))
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return 0, err
	}
	n, err := result.RowsAffected()
	return int(n), err
}

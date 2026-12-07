// Copyright Istio Authors
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"errors"
	"os"

	"istio.io/bots/policybot/pkg/storage"
	"istio.io/bots/policybot/pkg/storage/postgres"
)

func openDatabase(ctx context.Context) (storage.Store, error) {
	dsn := os.Getenv("POLICYBOT_DATABASE_URL")
	if dsn == "" {
		return nil, errors.New("POLICYBOT_DATABASE_URL is required")
	}
	return postgres.NewStore(ctx, dsn)
}

CREATE TABLE IF NOT EXISTS Orgs (
  OrgLogin text NOT NULL,
  Company text,
  Description text,
  AvatarURL text,
  PRIMARY KEY (OrgLogin)
);

CREATE TABLE IF NOT EXISTS Maintainers (
  OrgLogin text NOT NULL,
  UserLogin text NOT NULL,
  Paths text[],
  Emeritus boolean NOT NULL,
  CachedInfo text NOT NULL,
  PRIMARY KEY (OrgLogin, UserLogin),
  FOREIGN KEY (OrgLogin) REFERENCES Orgs (OrgLogin) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS Members (
  OrgLogin text NOT NULL,
  UserLogin text NOT NULL,
  CachedInfo text,
  PRIMARY KEY (OrgLogin, UserLogin),
  FOREIGN KEY (OrgLogin) REFERENCES Orgs (OrgLogin) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS Repos (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  Description text NOT NULL,
  RepoNumber bigint NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName),
  FOREIGN KEY (OrgLogin) REFERENCES Orgs (OrgLogin) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS BotActivity (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  LastIssueSyncStart timestamptz NOT NULL,
  LastIssueCommentSyncStart timestamptz NOT NULL,
  LastPullRequestReviewCommentSyncStart timestamptz NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS CoverageData (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  BranchName text NOT NULL,
  PackageName text NOT NULL,
  Sha text NOT NULL,
  TestName text NOT NULL,
  Type text NOT NULL,
  CompletedAt timestamptz NOT NULL,
  StmtsCovered bigint NOT NULL,
  StmtsTotal bigint NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, BranchName, PackageName, Sha, TestName),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS IssueCommentEvents (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  IssueNumber bigint NOT NULL,
  IssueCommentID bigint NOT NULL,
  CreatedAt timestamptz NOT NULL,
  Action text NOT NULL,
  Actor text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, IssueNumber, IssueCommentID, CreatedAt),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS IssueComments (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  IssueNumber bigint NOT NULL,
  IssueCommentID bigint NOT NULL,
  Author text NOT NULL,
  Body text NOT NULL,
  CreatedAt timestamptz NOT NULL,
  UpdatedAt timestamptz NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, IssueNumber, IssueCommentID),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS IssueEvents (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  CreatedAt timestamptz NOT NULL,
  IssueNumber bigint NOT NULL,
  Actor text NOT NULL,
  Action text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, CreatedAt),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS IssuePipelines (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  IssueNumber bigint NOT NULL,
  Pipeline text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, IssueNumber),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS Issues (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  IssueNumber bigint NOT NULL,
  Title text NOT NULL,
  Body text NOT NULL,
  CreatedAt timestamptz NOT NULL,
  UpdatedAt timestamptz NOT NULL,
  ClosedAt timestamptz NOT NULL,
  State text NOT NULL,
  Author text NOT NULL,
  Assignees text[],
  Labels text[],
  PRIMARY KEY (OrgLogin, RepoName, IssueNumber),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS Labels (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  LabelName text NOT NULL,
  Description text NOT NULL,
  Color text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, LabelName),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS PullRequestEvents (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  PullRequestNumber bigint NOT NULL,
  CreatedAt timestamptz NOT NULL,
  Action text NOT NULL,
  Actor text NOT NULL,
  Merged boolean NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, PullRequestNumber, CreatedAt),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS PullRequestReviewCommentEvents (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  PullRequestNumber bigint NOT NULL,
  PullRequestReviewCommentID bigint NOT NULL,
  CreatedAt timestamptz NOT NULL,
  Action text NOT NULL,
  Actor text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, PullRequestNumber, PullRequestReviewCommentID, CreatedAt),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS PullRequestReviewComments (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  PullRequestNumber bigint NOT NULL,
  PullRequestReviewCommentID bigint NOT NULL,
  Author text NOT NULL,
  Body text NOT NULL,
  CreatedAt timestamptz NOT NULL,
  UpdatedAt timestamptz NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, PullRequestNumber, PullRequestReviewCommentID),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS PullRequestReviewEvents (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  PullRequestNumber bigint NOT NULL,
  PullRequestReviewID bigint NOT NULL,
  CreatedAt timestamptz NOT NULL,
  Action text NOT NULL,
  Actor text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, PullRequestNumber, PullRequestReviewID, CreatedAt),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS PullRequestReviews (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  PullRequestNumber bigint NOT NULL,
  PullRequestReviewID bigint NOT NULL,
  Author text NOT NULL,
  Body text NOT NULL,
  SubmittedAt timestamptz NOT NULL,
  State text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, PullRequestNumber, PullRequestReviewID),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS PullRequests (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  PullRequestNumber bigint NOT NULL,
  UpdatedAt timestamptz NOT NULL,
  RequestedReviewers text[],
  Files text[],
  State text NOT NULL,
  CreatedAt timestamptz NOT NULL,
  ClosedAt timestamptz NOT NULL,
  MergedAt timestamptz NOT NULL,
  Labels text[],
  Author text NOT NULL,
  Assignees text[],
  Title text NOT NULL,
  Body text NOT NULL,
  HeadCommit text NOT NULL,
  BranchName text NOT NULL,
  Merged boolean NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, PullRequestNumber),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS RepoCommentEvents (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  RepoCommentID bigint NOT NULL,
  CreatedAt timestamptz NOT NULL,
  Action text NOT NULL,
  Actor text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, RepoCommentID, CreatedAt),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS RepoComments (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  CommentID bigint NOT NULL,
  Body text NOT NULL,
  Author text NOT NULL,
  CreatedAt timestamptz NOT NULL,
  UpdatedAt timestamptz NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, CommentID),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS MonitorStatus (
  MonitorName text NOT NULL,
  Status text NOT NULL,
  ProjectID text,
  TestID text NOT NULL,
  Description text,
  UpdatedTime timestamptz NOT NULL,
  FiredTimes bigint,
  LastFiredTime timestamptz,
  IsActive boolean,
  ClusterName text,
  Branch text NOT NULL DEFAULT '',
  PRIMARY KEY (TestID, MonitorName)
);

CREATE TABLE IF NOT EXISTS ReleaseQualTestMetadata (
  ClusterName text,
  ProjectID text,
  TestID text NOT NULL,
  Branch text,
  PrometheusLink text,
  GrafanaLink text,
  PRIMARY KEY (TestID)
);

CREATE TABLE IF NOT EXISTS TestResults (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  PullRequestNumber bigint NOT NULL,
  RunNumber bigint NOT NULL,
  TestName text NOT NULL,
  Done boolean NOT NULL,
  BaseSha text,
  CloneFailed boolean NOT NULL,
  FinishTime timestamptz,
  Result text,
  RunPath text NOT NULL,
  Sha bytea NOT NULL,
  StartTime timestamptz NOT NULL,
  TestPassed boolean,
  HasArtifacts boolean,
  Signatures text[],
  Artifacts text[],
  PRIMARY KEY (OrgLogin, RepoName, TestName, PullRequestNumber, RunNumber, Done),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS PostSubmitTestResults (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  RunNumber bigint NOT NULL,
  TestName text NOT NULL,
  Done boolean NOT NULL,
  BaseSha text,
  CloneFailed boolean NOT NULL,
  FinishTime timestamptz,
  Result text,
  RunPath text NOT NULL,
  Sha bytea NOT NULL,
  StartTime timestamptz NOT NULL,
  TestPassed boolean,
  HasArtifacts boolean,
  Signatures text[],
  Artifacts text[],
  PRIMARY KEY (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done),
  FOREIGN KEY (OrgLogin, RepoName) REFERENCES Repos (OrgLogin, RepoName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS SuiteOutcomes (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  RunNumber bigint NOT NULL,
  TestName text NOT NULL,
  BaseSha text,
  Done boolean NOT NULL,
  SuiteName text NOT NULL,
  Environment text NOT NULL,
  Multicluster boolean NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName),
  FOREIGN KEY (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done) REFERENCES PostSubmitTestResults (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS TestOutcomes (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  RunNumber bigint NOT NULL,
  TestName text NOT NULL,
  BaseSha text,
  Done boolean NOT NULL,
  SuiteName text NOT NULL,
  TestOutcomeName text NOT NULL,
  Type text NOT NULL,
  Outcome text NOT NULL,
  PRIMARY KEY (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName, TestOutcomeName),
  FOREIGN KEY (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName) REFERENCES SuiteOutcomes (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS FeatureLabels (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  RunNumber bigint NOT NULL,
  TestName text NOT NULL,
  BaseSha text,
  Done boolean NOT NULL,
  SuiteName text NOT NULL,
  TestOutcomeName text NOT NULL,
  Label text NOT NULL,
  Scenario text[],
  PRIMARY KEY (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName, TestOutcomeName),
  FOREIGN KEY (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName, TestOutcomeName) REFERENCES TestOutcomes (OrgLogin, RepoName, TestName, BaseSha, RunNumber, Done, SuiteName, TestOutcomeName) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS ConfirmedFlakes (
  OrgLogin text NOT NULL,
  RepoName text NOT NULL,
  PullRequestNumber bigint NOT NULL,
  RunNumber bigint NOT NULL,
  TestName text NOT NULL,
  Done boolean NOT NULL,
  PassingRunNumber bigint NOT NULL,
  IssueNum bigint,
  PRIMARY KEY (OrgLogin, RepoName, TestName, PullRequestNumber, RunNumber, Done, PassingRunNumber),
  FOREIGN KEY (OrgLogin, RepoName, TestName, PullRequestNumber, RunNumber, Done) REFERENCES TestResults (OrgLogin, RepoName, TestName, PullRequestNumber, RunNumber, Done) ON DELETE NO ACTION
);

CREATE TABLE IF NOT EXISTS Users (
  UserLogin text NOT NULL,
  Name text NOT NULL,
  Company text NOT NULL,
  AvatarUrl text NOT NULL,
  PRIMARY KEY (UserLogin)
);

CREATE TABLE IF NOT EXISTS UserAffiliation (
  UserLogin text NOT NULL,
  StartTime timestamptz NOT NULL,
  EndTime timestamptz NOT NULL,
  Organization text NOT NULL,
  Counter bigint,
  PRIMARY KEY (UserLogin, Counter),
  FOREIGN KEY (UserLogin) REFERENCES Users (UserLogin) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS pullrequests_author_idx ON PullRequests (OrgLogin, RepoName, Author);

CREATE INDEX IF NOT EXISTS testresults_sha_idx ON TestResults (OrgLogin, RepoName, Sha);

CREATE INDEX IF NOT EXISTS testresults_pr_idx ON TestResults (OrgLogin, RepoName, PullRequestNumber);

CREATE INDEX IF NOT EXISTS postsubmit_basesha_idx ON PostSubmitTestResults (BaseSha);

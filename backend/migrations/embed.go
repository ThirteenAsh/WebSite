// Package migrations embeds the SQL files used to initialize the database.
package migrations

import _ "embed"

//go:embed 001_init.sql
var InitialSchema string

//go:embed 002_repo_overrides.sql
var RepoOverridesSchema string

//go:embed 003_multiline_labels.sql
var MultilineLabelsSchema string

//go:embed 004_upload_groups.sql
var UploadGroupsSchema string

//go:embed 005_upload_rotation.sql
var UploadRotationSchema string

//go:embed 006_analytics.sql
var AnalyticsSchema string

//go:embed 007_repo_sync.sql
var RepoSyncSchema string

//go:embed 008_hidden_articles.sql
var HiddenArticlesSchema string

//go:embed 009_article_codes.sql
var ArticleCodesSchema string

//go:embed 010_projects.sql
var ProjectsSchema string

//go:embed 011_featured_order.sql
var FeaturedOrderSchema string

//go:embed 012_article_themes.sql
var ArticleThemesSchema string

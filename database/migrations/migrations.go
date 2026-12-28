package migrations

import "go.laravel.com/db"

//nolint:gochecknoglobals // Framework registry, read by bootstrap.Options.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_22_000001_create_sso_tables", Run: createSSOTables},
	{Name: "2026_12_28_000001_change_sessions_user_id_to_uuid", Run: changeSessionsUserIDToUUID},
}

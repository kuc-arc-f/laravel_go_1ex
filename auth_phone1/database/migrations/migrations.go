package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_10_064017_create_otps_table", Run: createOtpsTable},
	{Name: "2026_12_10_064043_create_mailsessions_table", Run: createMailsessionsTable},
	{Name: "2026_12_11_092124_create_otpsessions_table", Run: createOtpsessionsTable},
}

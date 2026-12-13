// The sidebar, llms.txt, and llms-full.txt use the same page order.
export const sidebar = [
	{
		label: 'Start',
		items: [
			{ slug: 'index', label: 'Introduction' },
			{ slug: 'installation', label: 'Install' },
			{ slug: 'first-migration' },
			{ slug: 'concepts/how-goose-works' },
		],
	},
	{
		label: 'Write migrations',
		items: [
			{ slug: 'migrations/sql' },
			{ slug: 'migrations/go' },
			{ slug: 'concepts/versioning' },
			{ slug: 'concepts/transactions' },
			{ slug: 'migrations/environment-variables', label: 'Variables in SQL' },
			{ slug: 'migrations/seed-data' },
		],
	},
	{
		label: 'Run migrations',
		items: [
			{ slug: 'run/embed', label: 'At startup in Go' },
			{ slug: 'run/deploy' },
			{ slug: 'run/locking' },
			{ slug: 'concepts/out-of-order' },
			{ slug: 'run/testing', label: 'Testing in Go' },
			{ slug: 'run/ci' },
		],
	},
	{
		label: 'Databases',
		items: [
			{ slug: 'databases/postgres', label: 'Postgres' },
			{ slug: 'databases/mysql' },
			{ slug: 'databases/sqlite' },
			{ slug: 'databases/clickhouse' },
			{ slug: 'databases/sql-server' },
			{ slug: 'databases/more', label: 'All databases and drivers' },
		],
	},
	{
		label: 'Reference',
		items: [
			{ slug: 'reference/commands', label: 'CLI commands' },
			{ slug: 'reference/environment-variables', label: 'CLI environment variables' },
			{ slug: 'reference/annotations', label: 'SQL annotations' },
			{ slug: 'reference/provider', label: 'Go provider' },
			{ slug: 'reference/custom-store' },
			{ slug: 'reference/docker-image' },
		],
	},
	{
		label: 'Guides',
		items: [
			{ slug: 'guides/ai-agents' },
			{ slug: 'guides/sqlc' },
			{ slug: 'guides/zero-downtime' },
			{ slug: 'guides/migrate-from-another-tool' },
		],
	},
];

// Old URLs (from the MkDocs site) and where they go now. The paths do not include the base.
export const moved = {
	'/documentation/annotations/': '/reference/annotations/',
	'/documentation/cli-commands/': '/reference/commands/',
	'/documentation/environment-variables/': '/reference/environment-variables/',
	'/documentation/provider/': '/reference/provider/',
	'/documentation/custom-store/': '/reference/custom-store/',
};

// The docs structure. The sidebar, llms.txt, and llms-full.txt all read it, so they stay in step.
//
// The groups follow the tasks of a reader, not the parts of the product:
// learn the model, write a migration, run it, then look up details in Reference.
export const sidebar = [
	{
		label: 'Start',
		items: [
			{ slug: 'index', label: 'Introduction' },
			{ slug: 'installation', label: 'Install' },
			{ slug: 'first-migration' },
		],
	},
	{
		label: 'Concepts',
		items: [
			{ slug: 'concepts/how-goose-works' },
			{ slug: 'concepts/versioning' },
			{ slug: 'concepts/transactions' },
			{ slug: 'concepts/out-of-order' },
		],
	},
	{
		label: 'Write migrations',
		items: [
			{ slug: 'migrations/sql', label: 'SQL migrations' },
			{ slug: 'migrations/go', label: 'Go migrations' },
			{ slug: 'migrations/seed-data' },
			{ slug: 'migrations/environment-variables', label: 'Environment variables' },
		],
	},
	{
		label: 'Run migrations',
		items: [
			{ slug: 'run/embed', label: 'Embedded in a Go binary' },
			{ slug: 'run/deploy' },
			{ slug: 'run/ci', label: 'In CI' },
			{ slug: 'run/locking' },
			{ slug: 'run/testing', label: 'Testing' },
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
			{ slug: 'databases/more' },
		],
	},
	{
		label: 'Reference',
		items: [
			{ slug: 'reference/commands', label: 'Commands' },
			{ slug: 'reference/environment-variables' },
			{ slug: 'reference/annotations', label: 'Annotations' },
			{ slug: 'reference/provider' },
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

// /goose/llms.txt: an index of the docs for agents and LLMs. See https://llmstxt.org
import type { APIRoute } from 'astro';
import { SITE, SUMMARY, listItem, posts, sections } from '../lib/markdown';

export const GET: APIRoute = async () => {
	const lines = [
		'# goose',
		'',
		`> ${SUMMARY}`,
		'',
		`Each page of these docs has a Markdown version at the page path plus \`.md\`. The complete docs in one file: ${SITE}/llms-full.txt`,
		'',
	];
	for (const section of await sections()) {
		if (section.docs.length === 0) continue;
		lines.push(`## ${section.label}`, '', ...section.docs.map(listItem), '');
	}
	lines.push(
		'## Optional',
		'',
		'- [Go package reference](https://pkg.go.dev/github.com/pressly/goose/v3): API documentation for the goose library',
		'- [Changelog](https://github.com/pressly/goose/blob/main/CHANGELOG.md): changes in each release',
		'- [Source code](https://github.com/pressly/goose)',
		...(await posts()).map((post) => listItem(post).replace('- [', '- [Blog: ')),
		''
	);
	return new Response(lines.join('\n'), {
		headers: { 'Content-Type': 'text/plain; charset=utf-8' },
	});
};

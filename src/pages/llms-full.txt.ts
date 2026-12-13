// /goose/llms-full.txt: all docs pages in one Markdown file, in sidebar order.
// Blog posts are not included: they describe goose at the time of writing and can be out of date.
import type { APIRoute } from 'astro';
import { SITE, SUMMARY, sections, toMarkdown } from '../lib/markdown';

export const GET: APIRoute = async () => {
	const parts = [
		`# goose documentation\n\n> ${SUMMARY}\n\nThis file holds every docs page. The index is at ${SITE}/llms.txt\n`,
	];
	for (const section of await sections()) {
		for (const doc of section.docs) parts.push(toMarkdown(doc));
	}
	return new Response(parts.join('\n---\n\n'), {
		headers: { 'Content-Type': 'text/plain; charset=utf-8' },
	});
};

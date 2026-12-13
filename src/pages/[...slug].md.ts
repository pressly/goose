// The Markdown version of each page: /goose/<page>.md
import type { APIRoute, GetStaticPaths } from 'astro';
import type { CollectionEntry } from 'astro:content';
import { allDocs, toMarkdown } from '../lib/markdown';

export const getStaticPaths: GetStaticPaths = async () =>
	(await allDocs()).map((doc) => ({ params: { slug: doc.id }, props: { doc } }));

export const GET: APIRoute = ({ props }) =>
	new Response(toMarkdown(props.doc as CollectionEntry<'docs'>), {
		headers: { 'Content-Type': 'text/markdown; charset=utf-8' },
	});

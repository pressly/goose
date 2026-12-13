// Export the CLI pages together so a sync cannot mix two builds.
import type { APIRoute } from 'astro';
import { allDocs, toOfflineMarkdown } from '../lib/markdown';
import { sidebar } from '../sidebar.mjs';

export const GET: APIRoute = async () => {
	const byId = new Map((await allDocs()).map((doc) => [doc.id, doc]));
	const pages = sidebar.flatMap((group) =>
		group.items.map(({ slug }) => {
			const doc = byId.get(slug);
			if (!doc?.body?.trim() || slug.startsWith('blog/')) {
				throw new Error(`Invalid CLI topic: ${slug}`);
			}
			return { topic: slug, markdown: toOfflineMarkdown(doc) };
		})
	);
	return Response.json({ version: 1, count: pages.length, pages });
};

// Tell crawlers and agents where the Markdown version of a page is.
import { defineRouteMiddleware } from '@astrojs/starlight/route-data';
import { hasMarkdown, markdownPath } from './lib/markdown';

export const onRequest = defineRouteMiddleware(async (context) => {
	const { entry, head } = context.locals.starlightRoute;
	if (!(await hasMarkdown(entry.id))) return;
	head.push({
		tag: 'link',
		attrs: { rel: 'alternate', type: 'text/markdown', href: markdownPath(entry.id) },
	});
});

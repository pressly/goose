// Markdown output for agents and LLMs: one `.md` file for each page, `llms.txt`, and
// `llms-full.txt`. All three are built from the same content files as the HTML pages.
import { getCollection, type CollectionEntry } from 'astro:content';
import { sidebar } from '../sidebar.mjs';

type Doc = CollectionEntry<'docs'>;

export const SITE = 'https://pressly.github.io/goose';
export const SUMMARY =
	'goose is a database migration tool for Go. It is a CLI and a library. Migrations are SQL files or Go functions. goose works with Postgres, MySQL, SQLite, ClickHouse, SQL Server, and other databases.';

const isPost = (doc: Doc) => doc.id.startsWith('blog/');

/** The URL of the HTML page. */
export function pageUrl(id: string): string {
	return id === 'index' ? `${SITE}/` : `${SITE}/${id}/`;
}

/** The URL of the Markdown version of a page. */
export function markdownUrl(id: string): string {
	return `${SITE}/${id}.md`;
}

/** The path of the Markdown version of a page, with the base path. */
export function markdownPath(id: string): string {
	return `${import.meta.env.BASE_URL.replace(/\/?$/, '/')}${docId(id)}.md`;
}

/** Pages that have a Markdown source. Pages that a plugin generates (blog lists) do not. */
export async function allDocs(): Promise<Doc[]> {
	const docs = await getCollection('docs');
	return docs.filter((doc) => typeof doc.body === 'string' && doc.id !== '404');
}

/**
 * Report whether a page has a Markdown version. Pages that a plugin generates (blog lists, tag
 * pages) are not in the content collection, so they have none.
 */
export async function hasMarkdown(id: string): Promise<boolean> {
	return (await allDocs()).some((doc) => doc.id === docId(id));
}

/** Starlight reports the home page with an empty id. Its content id is `index`. */
export function docId(id: string): string {
	return id === '' ? 'index' : id;
}

/** Docs pages in sidebar order, by group. */
export async function sections(): Promise<{ label: string; docs: Doc[] }[]> {
	const byId = new Map((await allDocs()).map((doc) => [doc.id, doc]));
	return sidebar.map((group) => ({
		label: group.label,
		docs: group.items.flatMap((item) => byId.get(item.slug) ?? []),
	}));
}

/** Blog posts, newest first. */
export async function posts(): Promise<Doc[]> {
	const docs = (await allDocs()).filter(isPost);
	return docs.sort((a, b) => (b.data.date?.valueOf() ?? 0) - (a.data.date?.valueOf() ?? 0));
}

const ASIDE_LABEL: Record<string, string> = {
	note: 'Note',
	tip: 'Tip',
	caution: 'Caution',
	danger: 'Danger',
};

/** Change site-only syntax to plain Markdown. */
function clean(body: string): string {
	return (
		body
			// `:::note` blocks become block quotes.
			.replace(
				/^:::(note|tip|caution|danger)(?:\[(.*?)\])?[ \t]*\n([\s\S]*?)\n:::[ \t]*$/gm,
				(_, kind: string, title: string | undefined, text: string) => {
					const lines = text.trim().split('\n');
					lines[0] = `**${title || ASIDE_LABEL[kind]}:** ${lines[0]}`;
					return lines.map((line) => (line ? `> ${line}` : '>')).join('\n');
				}
			)
			// Code fence attributes that only change the look of a block.
			.replace(/^(```\S*.*?)\s+frame="[^"]*"/gm, '$1')
			.replace(/^(```\S+.*?)\s+\{[\d,\s-]+\}/gm, '$1')
			// Internal links point to the Markdown version of the target page.
			.replace(/\]\(\/goose\/([^)#]*)(#[^)]*)?\)/g, (_, path: string, hash = '') => {
				const id = path.replace(/\/$/, '') || 'index';
				return `](${markdownUrl(id)}${hash})`;
			})
			// Images are local build assets. Keep the description.
			.replace(/!\[([^\]]*)\]\((?:\.\.\/)+assets\/[^)]*\)/g, '*(Image: $1)*')
			.replace(/^<!-- excerpt -->\n?/gm, '')
			.trim()
	);
}

function heading(doc: Doc): string[] {
	const head = [`# ${doc.data.title}`, ''];
	if (doc.data.description) head.push(`> ${doc.data.description}`, '');
	return head;
}

/** Format local links before clean() converts them to website URLs. */
export function toOfflineMarkdown(doc: Doc): string {
	const body = (doc.body ?? '').replace(
		/\[([^\]]+)\]\(\/goose\/([^)#]*)(?:#[^)]*)?\)/g,
		(_, label: string, path: string) => `${label} (\`goose docs ${path.replace(/\/$/, '') || 'index'}\`)`
	);
	return `${heading(doc).join('\n')}\n${clean(body)}\n`
		.replace(/^ +\t/gm, '    ')
		.replace(/[ \t]+$/gm, '');
}

/** A page as one Markdown document. */
export function toMarkdown(doc: Doc): string {
	const head = heading(doc);
	const facts = [`Source: ${pageUrl(doc.id)}`];
	if (isPost(doc) && doc.data.date) {
		facts.push(`Published: ${doc.data.date.toISOString().slice(0, 10)}`);
	}
	head.push(facts.join('  \n'), '');
	return `${head.join('\n')}\n${clean(doc.body ?? '')}\n`;
}

/** One line of a link list in `llms.txt`. */
export function listItem(doc: Doc): string {
	const note = doc.data.description ? `: ${doc.data.description}` : '';
	return `- [${doc.data.title}](${markdownUrl(doc.id)})${note}`;
}

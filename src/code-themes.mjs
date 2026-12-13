// Code block themes for the Marker design. File blocks use the light theme.
// Terminal blocks use the dark theme. The colors come from the goose logo.
import { ExpressiveCodeTheme } from '@astrojs/starlight/expressive-code';

const ink = '#1a0033';

export const markerLight = new ExpressiveCodeTheme({
	name: 'marker-light',
	type: 'light',
	colors: { 'editor.background': '#ffffff', 'editor.foreground': ink },
	tokenColors: [
		{ scope: ['comment', 'punctuation.definition.comment'], settings: { foreground: '#b53d17' } },
		{ scope: ['keyword', 'storage', 'keyword.operator.word'], settings: { foreground: '#05708f' } },
		{ scope: ['string', 'string punctuation'], settings: { foreground: '#6b2fb5' } },
		{ scope: ['constant.numeric', 'constant.language'], settings: { foreground: '#6b2fb5' } },
		{ scope: ['entity.name.type', 'support.type', 'entity.name.tag'], settings: { foreground: '#05708f' } },
		{ scope: ['entity.name.function', 'support.function'], settings: { foreground: ink } },
	],
});

export const markerDark = new ExpressiveCodeTheme({
	name: 'marker-dark',
	type: 'dark',
	colors: { 'editor.background': ink, 'editor.foreground': '#f3eefb' },
	tokenColors: [
		{ scope: ['comment', 'punctuation.definition.comment'], settings: { foreground: '#b3a9cc' } },
		{ scope: ['string', 'string punctuation'], settings: { foreground: '#7fe3f8' } },
		{ scope: ['keyword', 'storage', 'constant'], settings: { foreground: '#f8c820' } },
		{ scope: ['variable'], settings: { foreground: '#f9a58d' } },
	],
});

/**
 * Expressive Code plugin: terminal blocks use the dark theme, all other blocks use the light one.
 * Expressive Code reads `data-theme` on the wrapper of a block to select the theme.
 */
export function terminalTheme() {
	return {
		name: 'marker-terminal-theme',
		hooks: {
			postprocessRenderedBlockGroup: ({ renderedGroupContents, renderData }) => {
				const isTerminal = renderedGroupContents.some(({ renderedBlockAst }) =>
					[].concat(renderedBlockAst.properties?.className ?? []).includes('is-terminal')
				);
				renderData.groupAst.properties ??= {};
				renderData.groupAst.properties.dataTheme = isTerminal ? 'marker-dark' : 'marker-light';
			},
		},
	};
}

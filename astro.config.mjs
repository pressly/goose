// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightBlog from 'starlight-blog';
import { markerDark, markerLight, terminalTheme } from './src/code-themes.mjs';
import { moved, sidebar } from './src/sidebar.mjs';

// Starlight is the engine (Markdown, search, blog, sitemap). Every visible part of the page is
// replaced by the Marker design: see `components` and `customCss` below, and design/README.md.
export default defineConfig({
	site: 'https://pressly.github.io',
	base: '/goose',
	trailingSlash: 'always',
	// Keep the URLs of the old site working. Astro does not add the base to a redirect target.
	redirects: Object.fromEntries(Object.entries(moved).map(([from, to]) => [from, `/goose${to}`])),
	integrations: [
		starlight({
			title: 'goose',
			description: 'Manage database migrations with the goose CLI or Go library.',
			favicon: '/favicon.png',
			editLink: { baseUrl: 'https://github.com/pressly/goose/edit/docs/' },
			lastUpdated: true,
			routeMiddleware: './src/route-data.ts',
			customCss: [
				'@fontsource-variable/bricolage-grotesque/standard.css',
				'@fontsource/dm-mono/400.css',
				'@fontsource/dm-mono/500.css',
				'./src/styles/marker.css',
			],
			components: {
				Head: './src/components/Head.astro',
				PageFrame: './src/components/PageFrame.astro',
				Sidebar: './src/components/Sidebar.astro',
				TwoColumnContent: './src/components/TwoColumnContent.astro',
				PageSidebar: './src/components/PageSidebar.astro',
				PageTitle: './src/components/PageTitle.astro',
				Pagination: './src/components/Pagination.astro',
				ThemeProvider: './src/components/ThemeProvider.astro',
			},
			expressiveCode: {
				themes: [markerLight, markerDark],
				defaultProps: { overridesByLang: { shell: { wrap: true } } },
				useStarlightDarkModeSwitch: false,
				useStarlightUiThemeColors: false,
				useDarkModeMediaQuery: false,
				plugins: [terminalTheme()],
				styleOverrides: {
					borderRadius: '1rem',
					borderWidth: '2.5px',
					borderColor: '#1a0033',
					codeFontSize: '0.9rem',
					codeLineHeight: '1.65',
					codePaddingBlock: '1.1rem',
					codePaddingInline: '1.25rem',
					uiFontFamily: 'var(--__sl-font-mono)',
					uiFontSize: '0.8rem',
					frames: {
						// Terminal blocks get a blue shadow, file blocks an ink shadow.
						frameBoxShadowCssValue: ({ theme }) =>
							theme.type === 'dark' ? '5px 5px 0 #08c8f0' : '5px 5px 0 #1a0033',
						editorBackground: '#ffffff',
						editorTabBarBackground: '#e6f9fe',
						editorTabBarBorderColor: '#1a0033',
						editorTabBarBorderBottomColor: '#1a0033',
						editorActiveTabBackground: '#e6f9fe',
						editorActiveTabForeground: '#1a0033',
						editorActiveTabBorderColor: 'transparent',
						editorActiveTabIndicatorTopColor: 'transparent',
						editorActiveTabIndicatorBottomColor: '#1a0033',
						terminalBackground: '#1a0033',
						terminalTitlebarBackground: '#1a0033',
						terminalTitlebarForeground: '#b3a9cc',
						terminalTitlebarBorderBottomColor: '#3b2459',
						terminalTitlebarDotsOpacity: '0',
						inlineButtonBackground: ({ theme }) => (theme.type === 'dark' ? '#f3eefb' : '#1a0033'),
						inlineButtonBorder: ({ theme }) => (theme.type === 'dark' ? '#f3eefb' : '#1a0033'),
						inlineButtonForeground: ({ theme }) => (theme.type === 'dark' ? '#f3eefb' : '#1a0033'),
					},
				},
			},
			plugins: [
				starlightBlog({
					title: 'Blog',
					navigation: 'none',
					authors: {
						mfridman: {
							name: 'Mike Fridman',
							title: 'Maintainer',
							picture: 'https://github.com/mfridman.png',
							url: 'https://github.com/mfridman',
						},
					},
				}),
			],
			sidebar,
		}),
	],
});

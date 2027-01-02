// @ts-check
import { defineConfig } from 'astro/config';
import sitemap from '@astrojs/sitemap';
import starlight from '@astrojs/starlight';
import { unified } from '@astrojs/markdown-remark';
import breakPaths from './src/plugins/break-paths.mjs';
import remarkNeruDocs from './src/plugins/remark-neru-docs.mjs';
import { base, channel, ogImage, osScript, repo, repoRoot, sidebar, site, sitemapEntry, siteTitle } from './src/site.mjs';

export default defineConfig({
  site,
  base,
  trailingSlash: 'always',
  // Zero-specificity scoped styles, the cascade the site's CSS was written against.
  scopedStyleStrategy: 'where',
  outDir: `./dist/${channel}`,
  // Pages load on hover or focus, so a click opens them at once.
  prefetch: { prefetchAll: true, defaultStrategy: 'hover' },
  // Curly quotes, but two hyphens stay as they are, since they start a flag.
  markdown: { processor: unified({ remarkPlugins: [remarkNeruDocs], smartypants: { dashes: false } }) },
  integrations: [
    sitemap({ serialize: sitemapEntry }),
    starlight({
      title: siteTitle,
      description: 'Hints, grids and vim keys for your whole desktop.',
      logo: { src: './src/assets/neru-appicon.png', alt: 'Neru' },
      favicon: '/favicon.png',
      head: [
        { tag: 'script', content: osScript },
        { tag: 'link', attrs: { rel: 'apple-touch-icon', href: `${base}apple-touch-icon.png` } },
        { tag: 'meta', attrs: { property: 'og:image', content: ogImage } },
        { tag: 'meta', attrs: { property: 'og:image:alt', content: 'Neru, the mouse is now optional' } },
        { tag: 'meta', attrs: { name: 'twitter:card', content: 'summary_large_image' } },
        // Nightly duplicates the release docs, so search engines index the release.
        ...(channel === 'nightly'
          ? [{ tag: /** @type {const} */ ('meta'), attrs: { name: 'robots', content: 'noindex' } }]
          : []),
      ],
      lastUpdated: true,
      // A branded page in src/pages/404.astro replaces Starlight's.
      disable404Route: true,
      social: [
        { icon: 'github', label: 'GitHub', href: repo },
        { icon: 'discord', label: 'Discord', href: 'https://discord.gg/KZwnwr9dz6' },
      ],
      // Starlight's asides and heading links only touch the dirs listed here:
      // docs/ and the root CHANGELOG.md.
      markdown: { processedDirs: [repoRoot] },
      // Compositor configs in the Linux guides highlight as ini.
      // Shell blocks drop the untitled terminal frame, and long lines such as
      // install commands wrap instead of hiding past a scrollbar. A config
      // keeps its lines.
      expressiveCode: {
        shiki: { langAlias: { sway: 'ini', hyprlang: 'ini' } },
        defaultProps: { frame: 'code', wrap: true, hangingIndent: 2, overridesByLang: { toml: { wrap: false } } },
        plugins: [breakPaths()],
        // A file's name stays in its comment, and "Sway:" or "niri:" with it.
        frames: { extractFileNameFromCode: false },
        styleOverrides: { borderRadius: '8px', borderColor: 'var(--sl-color-hairline-light)' },
      },
      customCss: ['./src/styles/theme.css', './src/styles/figures.css'],
      components: {
        Footer: './src/components/Footer.astro',
        Head: './src/components/Head.astro',
        Header: './src/components/Header.astro',
        PageTitle: './src/components/PageTitle.astro',
        Sidebar: './src/components/Sidebar.astro',
        SocialIcons: './src/components/SocialIcons.astro',
      },
      sidebar: sidebar(),
    }),
  ],
});

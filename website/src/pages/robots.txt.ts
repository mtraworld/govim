// Only the one at the root counts. Nightly is left open, or a crawler would
// never see that its pages say noindex.
import { channelBases, site } from '../site.mjs';

export const GET = () => new Response(`User-agent: *\nAllow: /\n\nSitemap: ${new URL(`${channelBases.latest}sitemap-index.xml`, site).href}\n`);

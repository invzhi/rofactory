# Block Tales Site — SvelteKit Static Architecture Reference

**用途：** 新游戏站施工对照清单。最终部署物必须是 `build/` 中可由普通静态文件服务器直接托管的 HTML/CSS/JS/图片。

## 不可破坏的静态约束

- 使用 SvelteKit、TypeScript、`@sveltejs/adapter-static`。
- 根布局设置 `prerender = true`，保留 SSR，使构建时输出有完整正文和 SEO 标签的 HTML。
- `adapter-static` 保持 `strict: true`，不设置 SPA `fallback`。
- 禁止 `+page.server.ts`、form actions、运行时 API、数据库和仅在 Node/Edge/Serverless 中存在的逻辑。
- `[slug]` 路由必须用 `entries()` 穷举；`sitemap.xml/+server.ts` 只在构建期运行并输出静态 XML。

## 目录结构

```text
{site-a}/ 或 {site-b}/
├── svelte.config.js                 ← adapter-static（必须）
├── src/
│   ├── app.css
│   ├── lib/
│   │   ├── components/
│   │   │   ├── Header.svelte       ← 顶部导航（必须）
│   │   │   └── Footer.svelte       ← 底部免责（必须）
│   │   ├── data/
│   │   │   ├── game.config.json    ← 游戏配置（必须）
│   │   │   ├── pickaxes.json       ← 主数据（必须）
│   │   │   └── codes.json          ← codes 数据
│   │   ├── data.ts                 ← getter 函数（必须）
│   │   └── seo.ts                  ← Schema 构建函数（必须）
│   └── routes/
│       ├── +layout.ts              ← 全站 prerender 选项（必须）
│       ├── +layout.svelte          ← 根布局（必须）
│       ├── +page.svelte            ← 首页
│       ├── +error.svelte           ← 应用内错误页
│       ├── 404/+page.svelte        ← 404 内容页
│       ├── sitemap.xml/+server.ts  ← 构建期静态 sitemap（必须）
│       ├── codes/+page.svelte      ← Hub 页面
│       ├── calculator/+page.svelte ← Hub 页面
│       ├── tier-list/
│       │   ├── +page.svelte        ← 列表总页
│       │   └── [slug]/
│       │       ├── +page.ts        ← entries + 静态数据加载（必须）
│       │       └── +page.svelte    ← 详情页（必须）
│       ├── beginner-guide/+page.svelte
│       ├── updates/+page.svelte
│       ├── about/+page.svelte
│       ├── terms/+page.svelte
│       └── privacy-policy/+page.svelte
├── static/
│   ├── 404.html                    ← 静态托管未知路径兜底
│   ├── robots.txt
│   ├── favicon.svg
│   └── og-default.jpg              ← OG 默认图（必须）
└── scripts/
    └── git-deploy.py               ← 部署脚本（按需）
```

## `svelte.config.js` 标准配置

```javascript
import adapter from "@sveltejs/adapter-static";
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";

/** @type {import('@sveltejs/kit').Config} */
const config = {
  preprocess: vitePreprocess(),
  kit: {
    adapter: adapter({
      pages: "build",
      assets: "build",
      fallback: undefined,
      strict: true,
    }),
  },
};

export default config;
```

不要添加 `fallback: '200.html'`。那会把未生成的 URL 交给 SPA shell，不符合本 skill 的纯静态 SEO 要求。

## 根布局标准模板

`src/routes/+layout.ts`：

```typescript
export const prerender = true;
export const trailingSlash = "always";
```

`trailingSlash` 应与托管平台匹配；静态主机不能把 `/a` 映射到 `/a.html` 时使用 `'always'`，生成 `/a/index.html`。禁止设置 `ssr = false`。

`src/routes/+layout.svelte`：

```svelte
<script lang="ts">
  import type { Snippet } from 'svelte';
  import '../app.css';
  import Header from '$lib/components/Header.svelte';
  import Footer from '$lib/components/Footer.svelte';

  let { children }: { children: Snippet } = $props();
</script>

<svelte:head>
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <link rel="icon" href="/favicon.svg" type="image/svg+xml" />
</svelte:head>

<Header />
<main class="min-h-[calc(100vh-180px)]">
  {@render children()}
</main>
<Footer />
```

每个 `+page.svelte` 自己输出唯一的 `<title>`、description、canonical、OpenGraph 和 Twitter 标签。首页也不例外；不要依赖客户端脚本补 SEO。

## Header 标准模板

```svelte
<script lang="ts">
  import { getGameConfig } from '$lib/data';
  const config = getGameConfig();

  const navigation = [
    { href: '/tier-list/', label: 'Tier List' },
    { href: '/calculator/', label: 'Calculator' },
    { href: '/codes/', label: 'Codes' },
    { href: '/beginner-guide/', label: 'Guide' },
    { href: '/updates/', label: 'Updates' }
  ];
</script>

<header class="sticky top-0 z-50 border-b bg-white/80 backdrop-blur-sm">
  <div class="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
    <a href="/" class="text-lg font-bold">{config.game.name}</a>
    <nav aria-label="Primary navigation" class="flex items-center gap-1 text-sm">
      {#each navigation as item}
        <a href={item.href} class="rounded-md px-3 py-2">{item.label}</a>
      {/each}
    </nav>
  </div>
</header>
```

必须使用真实 `<a href>`。这样无 JavaScript 时仍可导航，SvelteKit prerender crawler 也能发现静态页面。

## Footer 标准模板

```svelte
<script lang="ts">
  import { getGameConfig } from '$lib/data';
  const config = getGameConfig();
</script>

<footer class="mt-16 border-t py-8">
  <div class="mx-auto max-w-6xl px-4 text-center text-sm text-gray-500">
    <p>
      {config.game.name} Guide & Tools — Fan-made companion site. Not affiliated
      with Roblox or {config.game.developer}.
    </p>
    <nav aria-label="Legal">
      <a href="/about/">About</a>
      <a href="/terms/">Terms</a>
      <a href="/privacy-policy/">Privacy</a>
    </nav>
  </div>
</footer>
```

## `lib/data.ts` 标准结构

```typescript
import mainData from "$lib/data/pickaxes.json";
import configData from "$lib/data/game.config.json";

export interface ItemType {
  id: string;
  slug: string;
  name: string;
  description: string;
}

export interface GameConfig {
  game: { name: string; developer: string };
  seo: { baseUrl: string; siteTitle: string; siteDescription: string };
  routes: { path: string; priority: number }[];
}

const items = (mainData as { items: ItemType[] }).items;
const config = configData as GameConfig;

export function getItems(): ItemType[] {
  return items;
}

export function getItemBySlug(slug: string): ItemType | undefined {
  return items.find((item) => item.slug === slug);
}

export function getGameConfig(): GameConfig {
  return config;
}
```

所有 import 在构建期解析本地文件。禁止在页面加载时向自建 API 再取一遍相同数据。

## `lib/seo.ts` 标准结构

```typescript
export function buildBreadcrumbSchema(items: { name: string; item: string }[]) {
  return {
    "@context": "https://schema.org",
    "@type": "BreadcrumbList",
    itemListElement: items.map((item, index) => ({
      "@type": "ListItem",
      position: index + 1,
      name: item.name,
      item: item.item,
    })),
  };
}

export function buildFAQSchema(faqs: { question: string; answer: string }[]) {
  return {
    "@context": "https://schema.org",
    "@type": "FAQPage",
    mainEntity: faqs.map((faq) => ({
      "@type": "Question",
      name: faq.question,
      acceptedAnswer: { "@type": "Answer", text: faq.answer },
    })),
  };
}

export function serializeJsonLd(value: unknown): string {
  return JSON.stringify(value).replace(/</g, "\\u003c");
}
```

## 构建期 sitemap 模板

`src/routes/sitemap.xml/+server.ts`：

```typescript
import { getGameConfig, getItems } from "$lib/data";
import type { RequestHandler } from "./$types";

export const prerender = true;

function escapeXml(value: string): string {
  const entities: Record<string, string> = {
    "<": "&lt;",
    ">": "&gt;",
    "&": "&amp;",
    "'": "&apos;",
    '"': "&quot;",
  };
  return value.replace(/[<>&'\"]/g, (character) => entities[character]);
}

export const GET: RequestHandler = () => {
  const config = getGameConfig();
  const staticUrls = config.routes.map((route) => ({
    loc: new URL(route.path, config.seo.baseUrl).href,
    priority: route.priority,
  }));
  const itemUrls = getItems().map((item) => ({
    loc: new URL(`/tier-list/${item.slug}/`, config.seo.baseUrl).href,
    priority: 0.8,
  }));
  const urls = [...staticUrls, ...itemUrls]
    .map(
      ({ loc, priority }) =>
        `<url><loc>${escapeXml(loc)}</loc><priority>${priority}</priority></url>`,
    )
    .join("");

  return new Response(
    `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${urls}</urlset>`,
    {
      headers: { "content-type": "application/xml; charset=utf-8" },
    },
  );
};
```

这个 `+server.ts` 仅在 `npm run build` 时执行，产物是 `build/sitemap.xml`，不是线上 API。

## `[slug]` 静态详情页标准结构

`src/routes/tier-list/[slug]/+page.ts`：

```typescript
import { error } from "@sveltejs/kit";
import { getGameConfig, getItemBySlug, getItems } from "$lib/data";
import type { PageLoad } from "./$types";

export function entries() {
  return getItems().map((item) => ({ slug: item.slug }));
}

export const load: PageLoad = ({ params }) => {
  const item = getItemBySlug(params.slug);
  if (!item) error(404, "Item not found");
  return { item, config: getGameConfig() };
};
```

`src/routes/tier-list/[slug]/+page.svelte`：

```svelte
<script lang="ts">
  import { buildBreadcrumbSchema, serializeJsonLd } from '$lib/seo';
  import type { PageData } from './$types';
  let { data }: { data: PageData } = $props();

  const canonical = new URL(`/tier-list/${data.item.slug}/`, data.config.seo.baseUrl).href;
  const breadcrumbs = buildBreadcrumbSchema([
    { name: 'Home', item: data.config.seo.baseUrl },
    { name: 'Tier List', item: new URL('/tier-list/', data.config.seo.baseUrl).href },
    { name: data.item.name, item: canonical }
  ]);
</script>

<svelte:head>
  <title>{data.item.name} — {data.config.game.name} Guide</title>
  <meta name="description" content={data.item.description} />
  <link rel="canonical" href={canonical} />
  <meta property="og:title" content={`${data.item.name} — ${data.config.game.name} Guide`} />
  <meta property="og:description" content={data.item.description} />
  <meta property="og:url" content={canonical} />
  <meta property="og:image" content={new URL('/og-default.jpg', data.config.seo.baseUrl).href} />
  <script type="application/ld+json">{@html serializeJsonLd(breadcrumbs)}</script>
</svelte:head>

<article class="mx-auto max-w-4xl px-4 py-10">
  <nav aria-label="Breadcrumb" class="mb-6 text-sm">
    <a href="/">Home</a> / <a href="/tier-list/">Tier List</a> / {data.item.name}
  </nav>
  <h1>{data.item.name}</h1>
  <p>{data.item.description}</p>
</article>
```

## 404 规则

- `src/routes/+error.svelte` 处理 SvelteKit 已知路由中的加载错误。
- `src/routes/404/+page.svelte` 提供可预渲染、可人工访问的完整 404 内容。
- `static/404.html` 供 Cloudflare Pages 等静态托管平台处理未知 URL；至少包含 `noindex`、错误说明和返回首页的链接。
- 不要用 SPA fallback 冒充 404，也不要让未知 URL 返回 200。

## 构建验收

```bash
npm run check
npm run build
find build -type f | sort
```

验收时确认：首页、所有 Hub 页、每个动态 slug、`404.html`、`robots.txt` 和 `sitemap.xml` 都在 `build/` 中；随机打开生成的 HTML，正文、title、description、canonical 和 OG 标签必须无需运行 JavaScript即可读到。

## `scripts/git-deploy.py` 标准脚本

```python
#!/usr/bin/env python3
"""Git add + commit + push for {project-name}."""
import subprocess
import sys

project = "/path/to/your/project"
message = sys.argv[1] if len(sys.argv) > 1 else "chore: update"

for command in [
    ["git", "add", "-A"],
    ["git", "commit", "-m", message],
    ["git", "push"],
]:
    result = subprocess.run(command, cwd=project, capture_output=True, text=True)
    if result.returncode != 0:
        print("STDERR:", result.stderr.strip())
        sys.exit(result.returncode)
    if result.stdout.strip():
        print(result.stdout.strip())
```

# Survive Zombie Arena — 建站执行参考

## 项目信息

```
游戏: Survive Zombie Arena
开发商: Nectarforge Studios
Game ID: 114204398207377
上线: 2025-12-13
访问量: 170.8M visits
域名: {site-domain}.net
临时 CF Pages: https://a1121481.{project-name}.pages.dev
```

## 关键词研究结论（Step 1）

### 高需求关键词

| 关键词                              | 竞争度 | 优先级 |
| ----------------------------------- | ------ | ------ |
| survive zombie arena codes          | 高     | P0     |
| survive zombie arena tier list      | 中     | P0     |
| survive zombie arena best class     | 中     | P0     |
| survive zombie arena beginner guide | 低     | P0     |
| survive zombie arena weapons        | 低     | P1     |
| survive zombie arena wave guide     | 低     | P1     |
| survive zombie arena loadout        | 低     | P1     |
| survive zombie arena necromancer    | 低     | P1     |
| survive zombie arena credits        | 低     | P1     |

### 竞品分析

| 竞品                     | URL                                 | 弱点                 |
| ------------------------ | ----------------------------------- | -------------------- |
| {site-domain}.com (wiki) | {site-domain}.com                   | 有首页但无结构化攻略 |
| IGN Wiki                 | ign.com/survive-zombie-arena-roblox | 只有 codes           |
| games.gg                 | games.gg/roblox/guides              | 无专属 codes 页      |
| ProGameGuides            | progameguides.com                   | 无武器库             |

## 路由架构（Hub + Spoke）

```
/                           主页
/codes                      Codes 列表 ✅
/classes                    职业总览 ✅
/classes/[slug]             职业详情 ×9 ✅
/tier-list                  排行榜 ✅
/weapons                    武器表 ✅
/wave-guide                 波浪攻略 ✅
/loadouts                   Build 推荐 ✅
/credits-guide              Credits 路线 ✅
/beginner-guide             新手指南 ✅
/updates                    版本动态 ✅
/about                      关于页 ✅
/terms                      服务条款 ✅
/privacy-policy             隐私政策 ✅
/sitemap.xml                ✅
/robots.txt                 ✅
/404                       404 内容页 ✅
/404.html                  静态托管 404 兜底 ✅
```

## 技术栈

- SvelteKit + `@sveltejs/adapter-static`（`strict: true`、无 SPA fallback）
- Tailwind CSS v4 (`@tailwindcss/postcss`)
- TypeScript
- 项目路径: `/Users/zirer/Projects/{repo-name}/`

根 `src/routes/+layout.ts` 必须导出 `prerender = true` 和适合静态主机的 `trailingSlash`。保持 SSR 开启，以便构建阶段生成完整 HTML；部署后不需要 Node、Edge 或 Serverless runtime。

## 关键陷阱（遇到过的）

### 1. 不要设置 SPA fallback

`adapter-static` 不设置 `fallback: '200.html'`。所有 SEO 路由都必须在 `build/` 中有真实 HTML，未知 URL 由 `404.html` 处理。

### 2. 动态参数漏掉 `entries()`

`src/routes/classes/[slug]/+page.ts` 和其他参数化路由必须从本地数据导出全部 `entries()`。否则静态构建不会生成对应详情页。

### 3. sitemap 必须是构建期静态资源

使用 `src/routes/sitemap.xml/+server.ts` 时必须导出 `prerender = true`；它只能读取本地数据并在构建时生成 XML。`robots.txt` 直接放在 `static/robots.txt`。

## Sitemap 内容（26 页）

- 13 个静态路由
- 9 个职业详情页（`/classes/[slug]`）
- 4 个武器详情页（`/weapons/[slug]`）— 注：本次未实现 weapons/[slug]，可直接访问 `/weapons` 总览页

## `$lib/data.ts` 结构

```ts
export const GAME_CONFIG = { seo, stats, links }
export const ACTIVE_CODES = [{ code, reward, source, reliability }]
export const EXPIRED_CODES = [{ code, reward, expired }]
export const CLASSES = [{ slug, name, rarity, description, soloTier, teamTier, abilities, bestFor }]
export const WEAPONS = [{ slug, name, type, damage, fireRate, magSize, unlockWave, tier }]
export const WAVE_STRATEGY = { early, mid, late }
export const LOADOUTS = [{ slug, name, description, class, weapons, upgrades, creditsGoal, tier }]
```

## Footer 导航模板

```svelte
<a href="/about/">About</a>
<a href="/terms/">Terms</a>
<a href="/privacy-policy/">Privacy</a>
```

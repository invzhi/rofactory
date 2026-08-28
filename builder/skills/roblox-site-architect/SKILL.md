---
name: roblox-site-architect
description: 使用 SvelteKit 纯静态产物构建高流量 Roblox 游戏工具站的 SEO 架构与工程化方法论。覆盖从游戏词调研到页面构建、静态部署和每日关键词运营管道。
---

# 🏗️ Roblox Site Architect (RSA) Protocol v3.2

**Role**: SEO Architect (流量架构师)
**Core Function**: 拿到一个 Roblox 游戏名，从零构建完整工具站，并建立每日自动运营管道。

---

## ⚡ 执行原则（强制）

### 🚫 不要每步都问确认 — 直接执行

Skill 写了流程 → 直接走 → 遇到障碍再报告。

### 🚫 Hub 页面不需要确认

`/codes`, `/tier-list`, `/calculator` 等是**默认组成部分**，直接执行。

# 新站构建

## 📐 5 Phase 流程图

```
Phase 1              Phase 2              Phase 3              Phase 4              Phase 5
游戏调研        →    关键词挖掘       →    站点规划           →    站点构建          →   上线部署
(GAME RESEARCH)       (KEYWORD MINING)       (SITE PLANNING)        (SITE BUILDING)        (DEPLOY)
─────────────────────────────────────────────────────────────────────────────────────────────────
• 确认游戏信息        • 多源关键词抓取      • 选页面类型          • 搭建基础框架        • SEO 审计
• 找游戏数据源        • 价值评估            • 规划 Calculator     • 生成所有页面        • 验证构建
• 确定工具类型        • 决策矩阵            • 写游戏数据          • 填充内容           • 部署
• 找竞品站点                                  • 配 game.config   • 验证 Build          • 提交索引
```

---

## Phase 1: 游戏调研（GAME RESEARCH）

**目标**：确认游戏信息、数据来源、工具类型

### Step 1.1: 确认游戏基础信息

```bash
# 搜索游戏
web_search "Roblox {游戏名} official site:roblox.com"

# 确认游戏 ID（在 Roblox URL 里）
# https://www.roblox.com/games/{GAME_ID}/...
```

必查信息：

| 字段          | 来源                       |
| ------------- | -------------------------- |
| 游戏名        | Roblox 商店页              |
| 游戏 ID       | URL 中的数字               |
| 开发者        | Roblox 商店页              |
| 类型（Genre） | Roblox 商店页              |
| 当前版本      | YouTube 搜索 "Update"      |
| 热度数据      | Roblox 商店页（喜欢/访问） |

### Step 1.2: 判断工具类型（决策树）

```
游戏有哪些可"算"机制？
│
├─ 有属性点/技能点分配？
│   └─ → 加点模拟器（Stat Calculator）
│
├─ 有抽卡/开箱/Gacha？
│   └─ → 抽卡模拟器（Fruit/Loot Simulator）
│
├─ 有武器/角色有不同数值？
│   └─ → DPS计算器 / 伤害计算器
│
├─ 有升级/刷装备机制？
│   └─ → 升级路线计算器 / 刷怪路线
│
├─ 有多个角色/宠物/坐骑可以比较？
│   └─ → Tier List（排行比较工具）
│
└─ 有代码兑换系统？
    └─ → Codes 页面（+ 监控自动化）
```

**每种工具类型都必须实现为独立页面。**

### Step 1.3: 找游戏数据源

按优先级：

1. **YouTube 视频描述** — 创作者自己列的 Related Keywords
2. **Gaming Media** — Beebom, PCGamesN, Eurogamer, Pocket Tactics, Game8
3. **Roblox Wiki** — 官方 Wiki（如果有）
4. **Reddit** — 信号源，不是确认源
5. **TikTok** — 热度信号，不是数据源

---

## Phase 2: 关键词挖掘（KEYWORD MINING）

### Step 2.1: 多源关键词抓取

**来源一：YouTube 视频描述（最重要）**

```bash
# 搜索游戏最新视频
web_search "site:youtube.com {游戏名} update 2026"
```

在视频描述底部找 "Related Keywords" 块 — 这是创作者自己的 SEO 目标词，高价值。

**来源二：Gaming Media**

```bash
web_search "{游戏名} codes wiki guide Beebom"
web_search "{游戏名} tier list PCGamesN"
```

**来源三：Google 相关搜索**

```bash
web_search "{游戏名} calculator"
web_search "{游戏名} simulator"
web_search "{游戏名} codes free"
```

### Step 2.2: 关键词分类

| 类型       | 示例关键词                                          | 页面类型          |
| ---------- | --------------------------------------------------- | ----------------- |
| Codes      | `{游戏名} codes 2026`, `free {游戏名} codes`        | `/codes`          |
| Calculator | `{游戏名} calculator`, `{游戏名} damage calculator` | `/calculator`     |
| Tier List  | `{游戏名} tier list`, `best {游戏名} weapons`       | `/tier-list`      |
| Guide      | `{游戏名} guide`, `{游戏名} beginner guide`         | `/beginner-guide` |
| Wiki       | `{游戏名} wiki`, `{游戏名} all items`               | `/wiki`           |
| Update     | `{游戏名} update`, `{游戏名} new update`            | `/updates`        |

### Step 2.3: 价值评估

| 信号                                   | 评估                 |
| -------------------------------------- | -------------------- |
| YouTube 50K+ views in <7 days          | 高流量，确认需求     |
| Gaming media "new" 标签                | 新鲜内容，竞争不充分 |
| Beebom/PCGamesN 列出                   | 高权威信号           |
| Reddit only（无 gaming media）         | 未确认信号，仅监控   |
| YouTube description "Related Keywords" | 高意图，创作者验证   |

### Step 2.4: 决策

- **高价值**（高流量 + 低中竞争 + 低制作成本）→ 立即建
- **数据有误**（竞品数据过时/错误）→ 修正数据，不建新页
- **未确认信号**（仅 Reddit）→ 加入观察清单，不上线
- **无机会** → 报告"无新关键词"并结束

---

## Phase 3: 站点规划（SITE PLANNING）

### Step 3.1: 确定站点结构

基于 Phase 1-2 的调研结果，生成站点地图。

**必备页面**：

```
Hub 页面（核心变现页）:
  /calculator          ← 主工具页（必须）
  /codes               ← 兑换码（高流量）
  /tier-list           ← 排行榜

辅助内容页:
  /beginner-guide      ← 新手攻略
  /updates             ← 更新日志
  /wiki                ← 百科

技术页:
  /about               ← 关于
  /terms               ← 服务条款
  /privacy-policy      ← 隐私政策
  /404                 ← 404 内容页；部署产物同时提供 404.html
```

### Step 3.2: Calculator 类型选择（5种）

#### 类型 A：加点模拟器（Stat/Build Calculator）

**适用**：有属性点、技能树、觉醒系统的游戏
**功能**：选择加点方案 → 计算总属性/战斗力
**数据模型**：

```typescript
interface StatBuild {
  id: string;
  name: string;
  description: string;
  stats: Record<string, number>; // { strength: 50, defense: 200, ... }
  totalPower: number;
  bestFor: string[];
  tier: "S" | "A" | "B" | "C";
}
```

#### 类型 B：抽卡/掉落模拟器（Loot/Fruit Simulator）

**适用**：有抽卡、开箱、掉落的游戏
**功能**：模拟抽奖 → 展示结果（概率公示）
**数据模型**：

```typescript
interface LootPool {
  id: string;
  name: string;
  rarity: "Legendary" | "Epic" | "Rare" | "Common";
  probability: number; // 0.01 = 1%
  image?: string;
  description: string;
}

interface GachaBanner {
  id: string;
  name: string;
  startDate: string;
  endDate: string;
  rates: { legendary: number; epic: number; rare: number; common: number };
  items: LootPool[];
}
```

#### 类型 C：伤害/DPS 计算器（Damage Calculator）

**适用**：有武器、技能伤害值的游戏
**功能**：选择武器+技能 → 计算理论 DPS
**数据模型**：

```typescript
interface Weapon {
  id: string;
  name: string;
  damage: number;
  attackSpeed: number; // 秒/次
  criticalRate: number;
  criticalDamage: number;
  element?: string;
}

interface DamageResult {
  weaponId: string;
  avgDPS: number;
  maxDPS: number; // 暴击时
  effectiveDPS: number; // 考虑防御后
}
```

#### 类型 D：升级/刷怪路线计算器（Progression Calculator）

**适用**：有等级、刷怪、农场机制的游戏
**数据模型**：

```typescript
interface FarmSpot {
  id: string;
  name: string;
  location: string;
  levelRequired: number;
  expPerHour: number;
  goldPerHour: number;
  bestWeapon: string;
}
```

#### 类型 E：掉落表模拟器（Drop Table Simulator）

**适用**：有 Boss 掉落、宝箱掉落的游戏
**数据模型**：

```typescript
interface DropTable {
  sourceName: string;
  drops: {
    itemName: string;
    rarity: string;
    dropRate: number; // 0.05 = 5%
    minQuantity: number;
    maxQuantity: number;
  }[];
}
```

---

## Phase 4: 站点构建（SITE BUILDING）

### 技术基线：SvelteKit 纯静态站（强制）

- 使用 SvelteKit + TypeScript + `@sveltejs/adapter-static`，构建产物目录统一为 `build/`。
- 在根 `src/routes/+layout.ts` 中导出 `prerender = true`；保持 SSR 开启，让构建期输出完整 HTML，再在浏览器 hydration 提供计算器、复制按钮等交互。
- `adapter-static` 使用 `strict: true` 且不设置 SPA `fallback`。禁止依赖 Node、Serverless、Edge runtime、`+page.server.ts`、form actions、运行时 API 路由或数据库。
- 数据只来自仓库内的 JSON/TS 文件。允许 `+server.ts` 仅作为 `sitemap.xml` 等资源的**构建期生成器**，且必须导出 `prerender = true`；部署后不得有服务端代码。
- 所有静态页必须由真实 `<a href>` 内链可达；所有 `[slug]` 动态参数必须通过相邻 `+page.ts` 的 `entries()` 在构建期穷举。
- `pnpm run build` 后必须直接检查 `build/`：每条规划路由都有 HTML、`sitemap.xml`/`robots.txt`/`404.html` 存在，并且不能靠 SPA fallback 才能访问。

### ⚠️ HARD STOP — 第零步：强制预检（必须完成才能开始建站）

**这是本 skill 最高频失误点。**

#### 第零步：读游戏数据参考文件

先检查是否有该游戏的 session 数据文件：

```
skill_view(name='roblox-site-architect', file_path='references/{game-slug}-game-data.md')
```

**如果文件存在 → 用文件里的真实数据建站，不准自己编造任何游戏数值。**
**如果文件不存在 → 先完成 Phase 1 + Phase 2 调研，拿到真实数据后再建站。**

#### 第零步：视觉素材规范（HARD STOP — 建站前必须完成）

所有视觉素材**必须**来自真实游戏截图或自定义 SVG，**禁止用 emoji 或占位符**。

##### 素材清单

| 素材              | 文件路径                | 规格           | 来源                       |
| ----------------- | ----------------------- | -------------- | -------------------------- |
| **Favicon**       | `static/favicon.svg`    | SVG，32×32     | 自定义 SVG（游戏主题图标） |
| **App Icon**      | `static/favicon.svg`    | 同上，共用 SVG | 同上                       |
| **Hero 背景图**   | `static/hero-bg.jpg`    | 1280×720，JPG  | YouTube 视频截图           |
| **OG 社交分享图** | `static/og-default.jpg` | 1200×630，JPG  | YouTube 视频截图 resize    |

##### SVG Favicon 规范（强制）

```
技术要求：
- 格式：SVG（矢量，可缩放）
- 尺寸：viewBox="0 0 32 32"（渲染为 32×32 / 16×16）
- 放在 `static/` 目录，通过 `src/routes/+layout.svelte` 引用
- 引用方式：`<svelte:head><link rel="icon" href="/favicon.svg" type="image/svg+xml" /></svelte:head>`
- 禁止只用 emoji 字符（♠️ / ⛏️ 等）作为 favicon

设计规范：
- 深色渐变背景：#1e1e3f → #0d0d1a
- 主体图形：游戏的代表性符号（pickaxe / sword / gem 等）
- 金属光泽效果：金色/银色调点缀（#f59e0b / #94a3b8）
- 风格：简洁扁平化，辨识度强，缩到 16×16 仍可辨认

{Game Name} 参考实现：
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
  <defs>
    <linearGradient id="bg" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#1e1e3f"/>
      <stop offset="100%" stop-color="#0d0d1a"/>
    </linearGradient>
  </defs>
  <rect width="32" height="32" rx="6" fill="url(#bg)"/>
  <!-- 简化镐头形状，金色手柄，银色刃口 -->
  ...
</svg>
```

##### Hero 背景图规范

```
获取方式：
1. YouTube 搜索游戏名，找 gameplay 视频（推荐：游戏官方频道 / 大型创作者）
2. 提取视频 ID，从 YouTube thumbnail API 下载：
   curl -sL "https://img.youtube.com/vi/{videoId}/maxresdefault.jpg" -o static/hero-bg.jpg
3. 如果 maxresdefault 不存在，降级到 sddefault：sddefault.jpg

验证（必须执行）：
1. file static/hero-bg.jpg  → 确认是 JPEG
2. 用 PIL 检查尺寸：python3 -c "from PIL import Image; img=Image.open('static/hero-bg.jpg'); print(img.size)"
   → 必须是 1280×720 或更大，4:3 视频（如 1920×1080）crop/resize 到 1280×720
3. vision_analyze(image_url="file:///Users/zirer/Projects/{project}/static/hero-bg.jpg", question="Is this a real game screenshot? Describe what you see.")
   → 确认是真实游戏画面，排除频道封面、intro、logo

如果 YouTube 截图质量太差（640×480 sddefault）：用 PIL resize 到 1280×720，注明"low-res upscaled"
```

##### OG 社交分享图规范

```
尺寸：1200×630 px（JPG，质量 85）
命名：static/og-default.jpg（固定名称，所有页面默认共享）

生成方式：
python3 -c "
from PIL import Image
img = Image.open('static/hero-bg.jpg')
# Crop/resize to 1200x630 (approx 1.91:1 ratio)
w, h = img.size
target_ratio = 1200/630
current_ratio = w/h
if current_ratio > target_ratio:
    new_w = int(h * target_ratio)
    offset = (w - new_w) // 2
    img = img.crop((offset, 0, offset + new_w, h))
else:
    new_h = int(w / target_ratio)
    offset = (h - new_h) // 2
    img = img.crop((0, offset, w, offset + new_h))
img = img.resize((1200, 630), Image.LANCZOS)
img.save('static/og-default.jpg', 'JPEG', quality=85)
print('OG image saved: 1200x630')
"

在 `+layout.svelte` 或各页面的 `<svelte:head>` 中引用：
<meta property="og:image" content="{absoluteBaseUrl}/og-default.jpg" />
<meta property="og:image:width" content="1200" />
<meta property="og:image:height" content="630" />
<meta name="twitter:card" content="summary_large_image" />
<meta name="twitter:image" content="{absoluteBaseUrl}/og-default.jpg" />
```

##### 第零步验证清单（必须逐项确认）

开始 Step 4.1 前，输出以下验证结果：

```
[RSA 预检]
✅ 游戏数据文件已读：{文件名}
✅ 数据字段对照：{列出我即将写入的字段 vs 参考文件里的字段，全部匹配}
✅ 模板站组件已对照：{列出已核对的组件}
✅ 视觉素材已获取：
   - static/favicon.svg  — {已验证/未完成}
   - static/hero-bg.jpg  — {已验证/未完成，尺寸}
   - static/og-default.jpg — {已验证/未完成，尺寸}
✅ 视觉素材来源审查：{确认来自真实游戏截图，不是 emoji/占位符}
✅ 无自创数据：{确认没有编造任何游戏数值}
→ 可以开始建站
```

**没有输出这个验证清单，不准进入 Step 4.1。**

---

#### 第零步验证清单（必须逐项确认）

开始 Step 4.1 前，输出以下验证结果：

```
[RSA 预检]
✅ 游戏数据文件已读：{文件名}
✅ 数据字段对照：{列出我即将写入的字段 vs 参考文件里的字段，全部匹配}
✅ 模板站组件已复制：{列出已从 resources/ 复制的组件}
✅ 视觉素材已获取：
   - static/favicon.svg  — {已验证/未完成}
   - static/hero-bg.jpg  — {已验证/未完成，尺寸}
   - static/og-default.jpg — {已验证/未完成，尺寸}
✅ 视觉素材来源审查：{确认来自真实游戏截图，不是 emoji/占位符}
✅ 无自创数据：{确认没有编造任何游戏数值}
→ 可以开始建站
```

**没有输出这个验证清单，不准进入 Step 4.1。**

---

### Step 4.3: 生成 Calculator 页面

**数据文件**：`src/lib/data/calculator-{type}.json`
**页面文件**：`src/routes/calculator/+page.svelte`

**通用结构**：

- 在 `<script lang="ts">` 中使用 Svelte 响应式状态（Svelte 5 推荐 `$state` / `$derived`）
- 浏览器专属 API 只放事件处理器或 `onMount` 中，不能阻止构建期 prerender
- 实时显示计算结果
- 初始工具内容必须出现在 prerender HTML 中，不能只在客户端挂载后出现

**SEO 元数据**：

```svelte
<svelte:head>
  <title>{游戏名} Calculator — {具体功能} ({年份})</title>
  <meta name="description" content="Calculate {具体功能} for {游戏名}. Updated {日期}." />
  <link rel="canonical" href="{absoluteBaseUrl}/calculator" />
</svelte:head>
```

**FAQ Schema**（必须加，Google 精选片段）：

```svelte
<script lang="ts">
  import { buildFAQSchema, serializeJsonLd } from '$lib/seo';
  const faqSchema = buildFAQSchema([
    { question: 'How to use the {游戏名} Calculator?', answer: 'Select your...' },
    { question: 'Is the {游戏名} Calculator free?', answer: 'Yes, completely free.' }
  ]);
</script>

<svelte:head>
  <script type="application/ld+json">{@html serializeJsonLd(faqSchema)}</script>
</svelte:head>
```

### Step 4.4: 生成 Codes 页面

Codes 页面的数据结构（`src/lib/data/codes.json`）：

```typescript
interface Code {
  code: string; // 兑换码
  reward: string; // 奖励描述
  source: string; // Beebom / PCGamesN / Reddit
  addedDate: string; // YYYY-MM-DD
  status: "active" | "expired";
  isNew?: boolean; // 7天内新增的
}
```

Codes 页面的标准结构：

1. **Hero Section** — H1 包含 "Codes" + 游戏名 + 最后更新时间
2. **Active Codes Table** — 绿色徽章 + 一键复制按钮
3. **Expired Codes Section** — 灰色，降低权重
4. **How to Redeem** — 步骤说明
5. **FAQ Schema**

### Step 4.5: 生成 Tier List 页面

Tier List 的数据结构（`src/data/tier-list.json`）：

```typescript
interface TierItem {
  id: string;
  name: string;
  tier: "S" | "A" | "B" | "C" | "D";
  image?: string;
  description: string;
  stats?: Record<string, number | string>;
  bestBuilds?: string[];
  counters?: string[];
  updatedDate: string;
}
```

### Step 4.6: 其他页面生成

按照 `routes` 数组，依次生成：

- `/beginner-guide` — 新手攻略
- `/updates` — 更新日志
- `/wiki` — 百科页
- `/about` — 关于页
- `/terms` — 服务条款
- `/privacy-policy` — 隐私政策
- `src/routes/404/+page.svelte` — 404 内容页
- `static/404.html` — 静态托管平台的未知路径兜底；内容与 404 页面一致且包含返回首页链接

---

## 坑

0. **🚫 不要跳过 YouTube 调研就用假数据建站**
   这是本 skill 最高频失误。上一轮 {project-name} 就是没做 YouTube 调研，导致用假数据（6个乱编的pickaxe、错误的power值）建了一个垃圾站。
   **正确流程（Phase 1 + Phase 2 必须先跑完）**：
   - Phase 1：浏览器打开 Roblox 商店页 → 记录真实游戏ID/类型/在线人数/收藏数
   - Phase 2：YouTube 搜索 "site:youtube.com {游戏名} update 2026" → 找4-5个真实视频 → 逐个点进描述里挖游戏机制数据
   - **没看到真实游戏数据（pickaxe列表/video views/升级路径），不准开始建站**
   - 真实数据示例（AlphaShoe/74views视频）：Coal→Stone→Crystal→Crystal II 升级路径，1500个pickaxe后出Crystal
   - 真实数据示例（Bax/318万订阅）："I Took {Game Name} TOO FAR" → 揭露 Tier 10 系统

0b. **🚫 不要跳过 Header/Footer/动态路由等核心组件**
本 skill 最高频失误第二名：把 block-tales-site 当"参考资料"而不是"施工标准"，导致建出来的站缺导航、缺 Footer、缺动态详情页、缺数据管道。
**每次建新站，对照 `references/block-tales-site-architecture.md` 的核对清单逐项确认。**
必须覆盖：`+layout.svelte`（含 Header+Footer）、`Header.svelte`、`Footer.svelte`、`lib/data.ts`、`lib/seo.ts`、构建期生成的 `sitemap.xml/+server.ts`、带 `entries()` 的 `[slug]` 静态详情页、`scripts/git-deploy.py`、`static/og-default.jpg`

0c. **🚫 HARD STOP 没有执行机制**
HARD STOP 写了"读完才能继续"，但没有验证手段，导致 agent 读完仍然跳过。
**第零步验证清单必须输出，不输出就不能进入 Step 4.1。**

1. sitemap 忘记更新 — 新页面加 sitemap 才能被 Google 发现
2. 动态路由 `[slug]` 的 SEO 元数据必须在 `+page.svelte` 的 `<svelte:head>` 中由静态 `load` 数据生成；canonical 和 OG URL 必须是绝对 URL
3. YouTube 搜索结果页是唯一可靠数据源；视频详情页/oEmbed/cron 全部不可用
4. browser_navigate 后**立即** browser_snapshot，不滚动
5. 不要在 subagent 里跑 browser — 超时，在主 session 串行
6. YouTube URL 不带 `sp=` 参数 — 直接 `?search_query=...`
7. **数据驱动的 [slug] 路由**：相邻 `+page.ts` 必须导出 `entries()` 并从数据数组返回全部 slug；新增数据后 `pnpm run build` 应自动产出对应 HTML
8. **PageIntro 组件路径**是 `$lib/components/ui/PageIntro.svelte`
9. **`execute_code` 写 Svelte/TS/JSON 文件会破坏内容** — execute_code 的 Python triple-quoted heredoc 写入多行内容时，可能引入隐性字符错误。写 `.svelte`/TS/JSON → 用 `apply_patch` 或 `write_file`。execute_code 只用于目录创建、subprocess 调用、JSON 数据读取验证。

## Calculator 工具页 — 完整模板

### 数据模型速查

| 类型           | 数据文件                      | 页面路由      | 核心功能          |
| -------------- | ----------------------------- | ------------- | ----------------- |
| A: Stat        | `calculator-stat.json`        | `/calculator` | 加点方案→总战力   |
| B: Loot        | `calculator-loot.json`        | `/calculator` | 模拟抽卡/掉落概率 |
| C: Damage      | `calculator-damage.json`      | `/calculator` | DPS 计算          |
| D: Progression | `calculator-progression.json` | `/calculator` | 刷怪路线/升级时间 |
| E: Drop        | `calculator-drop.json`        | `/calculator` | Boss 掉落模拟     |

### Calculator 页面模板（类型 A: Stat Calculator）

```svelte
<script lang="ts">
  import calculatorData from '$lib/data/calculator-stat.json';
  import { getGameConfig } from '$lib/data';

  interface StatBuild {
    id: string;
    name: string;
    description: string;
    stats: Record<string, number>;
    totalPower: number;
    bestFor: string[];
    tier: 'S' | 'A' | 'B' | 'C';
  }

  const allStats = ['strength', 'defense', 'agility', 'intelligence', 'luck'] as const;
  const builds = calculatorData.builds as StatBuild[];
  const config = getGameConfig();
  const tierColors: Record<StatBuild['tier'], string> = {
    S: 'border-red-500/40 text-red-400',
    A: 'border-orange-500/40 text-orange-400',
    B: 'border-yellow-500/40 text-yellow-400',
    C: 'border-gray-500/40 text-gray-400'
  };

  let activeTab = $state<'presets' | 'custom'>('presets');
  let selectedBuildId = $state<string | null>(null);
  let customStats = $state<Record<(typeof allStats)[number], number>>({
    strength: 0,
    defense: 0,
    agility: 0,
    intelligence: 0,
    luck: 0
  });

  let selectedBuild = $derived(builds.find((build) => build.id === selectedBuildId));
  let customTotalPower = $derived(
    Object.values(customStats).reduce((sum, value) => sum + value, 0)
  );

  function getTier(power: number): StatBuild['tier'] {
    if (power >= 300) return 'S';
    if (power >= 200) return 'A';
    if (power >= 100) return 'B';
    return 'C';
  }

  function changeStat(stat: (typeof allStats)[number], delta: number) {
    customStats[stat] = Math.max(0, customStats[stat] + delta);
  }
</script>

<svelte:head>
  <title>{calculatorData.gameName} Calculator — Stat Builder</title>
  <meta
    name="description"
    content={`Plan a ${calculatorData.gameName} build and calculate its total power.`}
  />
  <link rel="canonical" href={new URL('/calculator/', config.seo.baseUrl).href} />
</svelte:head>

<main class="mx-auto max-w-5xl px-4 py-10">
  <header class="mb-8">
    <h1 class="mb-2 text-3xl font-extrabold">{calculatorData.gameName} Calculator</h1>
    <p class="text-gray-500">Plan your build. Updated {calculatorData.lastUpdated}.</p>
  </header>

  <div class="mb-6 flex gap-2" role="tablist" aria-label="Calculator mode">
    <button type="button" role="tab" aria-selected={activeTab === 'presets'} onclick={() => (activeTab = 'presets')}>
      Preset Builds
    </button>
    <button type="button" role="tab" aria-selected={activeTab === 'custom'} onclick={() => (activeTab = 'custom')}>
      Custom Build
    </button>
  </div>

  {#if activeTab === 'presets'}
    <div class="mb-8 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      {#each builds as build (build.id)}
        <button
          type="button"
          aria-pressed={selectedBuildId === build.id}
          onclick={() => (selectedBuildId = build.id)}
          class="rounded-xl border p-4 text-left"
        >
          <span class="font-bold">{build.name}</span>
          <span class={`ml-2 rounded border px-2 text-xs ${tierColors[build.tier]}`}>T{build.tier}</span>
          <p class="my-3 text-sm text-gray-500">{build.description}</p>
          <strong>Power: {build.totalPower.toLocaleString()}</strong>
        </button>
      {/each}
    </div>
  {:else}
    <div class="mb-8 grid gap-4 sm:grid-cols-2">
      {#each allStats as stat}
        <div class="rounded-xl border p-4">
          <span class="mb-2 flex justify-between font-semibold">
            <span>{stat.charAt(0).toUpperCase() + stat.slice(1)}</span>
            <output>{customStats[stat]}</output>
          </span>
          <span class="flex items-center gap-2">
            <button type="button" aria-label={`Decrease ${stat}`} onclick={() => changeStat(stat, -5)}>−</button>
            <input aria-label={stat} type="range" min="0" max="300" bind:value={customStats[stat]} />
            <button type="button" aria-label={`Increase ${stat}`} onclick={() => changeStat(stat, 5)}>+</button>
          </span>
        </div>
      {/each}
      <section class="rounded-xl border p-6 sm:col-span-2" aria-live="polite">
        <h2>Your Build — T{getTier(customTotalPower)}</h2>
        <strong class="text-4xl">{customTotalPower.toLocaleString()} Total Power</strong>
      </section>
    </div>
  {/if}

  {#if selectedBuild}
    <section class="mt-8 rounded-xl border p-6">
      <h2 class="text-xl font-bold">{selectedBuild.name} — Full Stats</h2>
      {#each allStats as stat}
        <p>{stat}: {selectedBuild.stats[stat] ?? 0}</p>
      {/each}
      <p>Best for: {selectedBuild.bestFor.join(', ')}</p>
    </section>
  {/if}

  <section class="mt-12 rounded-xl border p-6">
    <h2>Frequently Asked Questions</h2>
    <h3>How accurate is the calculator?</h3>
    <p>Stats use verified game data and are updated when the game changes.</p>
  </section>
</main>
```

---

## References（参考文件索引）

| 文件                                          | 内容                                                                                 |
| --------------------------------------------- | ------------------------------------------------------------------------------------ |
| `references/block-tales-site-architecture.md` | SvelteKit 纯静态架构清单（layout/components/data/sitemap/entries/[slug]）            |
| `references/keyword-to-page-pipeline.md`      | 关键词挖掘 7 步管道                                                                  |
| `references/{game-name}-game-data.md`         | 游戏数据示例（codes、更新时间线）                                                    |
| `references/codes-hub-template.md`            | Codes 页面模板                                                                       |
| `references/pickaxe-tycoon-game-data.md`      | {Game Name} session data (YouTube creators, pickaxe list, tier system, codes status) |
| `references/pickaxe-tycoon-retrospective.md`  | 建站复盘文档（2026-05-27）：过程回顾、Bug清单、经验总结、方法复盘，下次建站前必读    |

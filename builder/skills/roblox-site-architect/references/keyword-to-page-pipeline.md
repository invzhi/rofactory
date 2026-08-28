# Keyword-to-Page Pipeline

仅在需要完整关键词规划时读取本文件。

## 1. 挖掘

从 Roblox 官方页面、官方更新渠道、搜索结果、YouTube 描述和主流游戏媒体收集真实查询意图。Reddit、TikTok 与单一创作者内容只作为线索。

重点词簇：`codes`、`calculator`、`tier list`、`wiki`、`guide`、`update`，以及游戏独有的角色、物品和机制名。

## 2. 验证与评估

- 先确认关键词对应的游戏机制真实存在。
- 用搜索结果和近期内容判断需求、内容新鲜度和竞争强度。
- Codes 与数值类内容优先使用官方来源；否则至少两个独立可信来源交叉验证。
- Reddit-only 信号进入观察清单，不直接上线。

优先级 = 明确需求 + 可验证数据 + 可提供独特交互/信息价值。只有年份确属查询意图时才把年份写入标题。

## 3. 页面映射

一个主要搜索意图对应一个 canonical URL，避免重复页面互相竞争：

| 意图       | 路由示例                              |
| ---------- | ------------------------------------- |
| Calculator | `/calculator` 或 `/damage-calculator` |
| Codes      | `/codes`                              |
| Tier List  | `/tier-list`                          |
| Guide      | `/beginner-guide`                     |
| Wiki/实体  | `/wiki`、`/[slug]`                    |
| Update     | `/updates` 或 `/updates/[slug]`       |

SvelteKit 页面使用 `src/routes/.../+page.svelte`；动态参数只由相邻的通用 `+page.ts` 从本地静态数据校验和加载。禁止 `+page.server.ts`；所有路由必须在构建期 prerender。每页在 `<svelte:head>` 中设置唯一 title、description、canonical 与社交元数据，并加入相关内部链接。

## 4. 数据与验证

数据集中放在 `src/lib/data/` 或项目既有数据层，包含来源和更新时间。新 Codes 按核验日期排序，active/expired 明确分组。

发布前运行项目的检查与构建，预览目标 URL，并验证最终 HTML、结构化数据、404、sitemap 和内部链接。部署、提交或推送仅在用户任务明确包含这些操作时执行。

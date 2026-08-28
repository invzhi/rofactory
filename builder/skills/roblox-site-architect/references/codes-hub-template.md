# Codes Hub

仅在游戏有兑换系统且 Codes 已核验时创建 `src/routes/codes/+page.svelte`。

## 页面结构

1. H1、用途说明和最后核验时间。
2. Active Codes：奖励、来源、添加日期和带反馈的一键复制按钮。
3. How to Redeem：与当前游戏 UI 一致的步骤。
4. Expired Codes：单独分区，不伪装成可用。
5. 可见 FAQ 与内容一致的 JSON-LD。
6. 指向 Calculator、Tier List 或相关指南的内部链接。

数据放在 `src/lib/data/codes.*` 或项目既有数据层，至少包含 `code`、`reward`、`source`、`addedDate`、`status`。复制交互使用 Svelte 组件和 `navigator.clipboard`，同时提供成功/失败状态与键盘操作。

## 上线检查

- 每个 code 和 reward 可追溯；Reddit-only code 不发布。
- title、description、canonical、OG 与更新时间准确。
- active/expired 状态、复制按钮及移动端表格已测试。
- FAQ 只回答页面确实覆盖的问题，不声称保证代码永久有效。

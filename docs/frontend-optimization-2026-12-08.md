# SubHUB 前端优化改动说明

> 范围：`frontend/` 目录全部未提交改动
> 分支：`feat/p0-style-tokens`（基线 `main` @ `7fab5b4` / v0.55.4-provider.39）
> 日期：2026-12-07 ~ 2026-12-08
> 状态：已完成并通过 `sass` / `eslint` / `npm run build` 验证，**尚未提交**

---

## 0. 总览

| 维度 | 数据 |
|---|---|
| 改动文件 | 28 个（26 改 + 2 删） |
| 代码行变化 | +1897 / −2099（净减 202 行） |
| 业务代码裸色值残留 | **0 处**（`#hex` / `rgba()` 全部收敛到 token） |
| `app.scss` | 311 → 552 行（token 体系 + 共享布局类） |
| 破坏性变更 | 3 条旧 URL 失效（见 §5） |

改动主线：**先把样式底座收敛成 token → 再精简导航与信息架构 → 最后重做配置中心的布局与控件**。三步都由浅入深，前一步是后一步的前提。

---

## 1. 设计 Token 体系（P0）

**文件**：`frontend/src/css/app.scss`、`frontend/src/css/quasar.variables.scss`

### 1.1 建立语义变量

`app.scss` 的 `:root` 从零散色值扩成 8 组语义 token：

| 分组 | 变量示例 |
|---|---|
| 文本层级 | `--csf-text` / `-secondary` / `-muted` / `-subtle` / `--csf-link` |
| 背景层级 | `--csf-bg` / `-elevated` / `-muted` / `-sunken` |
| 半透明表面 | `--csf-surface-strong` / `-surface` / `-soft` / `-faint` / `-muted` / `--csf-field` / `--csf-overlay` |
| 描边 | `--csf-border` / `-subtle` / `-faint` / `-strong` |
| 主色梯度 | `--csf-primary` 及 `-soft` / `-soft-strong` / `-ring` / `-glow` / `-wash` |
| 语义色 | `--csf-success` / `--csf-negative` / `--csf-warning` / `--csf-info`（各带 `-soft` 底色） |
| 阴影 | `--csf-shadow-xs` → `-lg`，另有 `-field` / `-card` / `-dialog` / `-drawer` / `-focus-ring` 等专用项 |
| 圆角 / 间距 | 见 §1.2、§3 |

**17 个业务文件共 161 处裸色值全部替换为 token**，业务源码中已无 `#hex` / `rgba()`。

### 1.2 间距与圆角基准

- 间距：4px 基准 scale，`--csf-space-1` (4px) → `--csf-space-8` (32px)，另设布局语义间距 `--csf-gutter` / `--csf-page-padding` / `--csf-section-gap`。
- 圆角：按容器层级递减，`xs 6 / sm 8 / md 12 / lg 16`（外层大、内层小）；胶囊与圆点保留 `999px` / `50%`。

### 1.3 编译期 vs 运行时变量的边界

`quasar.variables.scss` 顶部加了明确注释：那里是**编译期 SCSS 变量**（Quasar 用它生成 `text-primary` 这类调色板类），运行时样式一律用 `app.scss` 的 `--csf-*`。改品牌色时两处必须同步，否则会出现两套色值。

### 1.4 修掉的两个隐性缺陷

- 批量替换误拆了复合阴影 → 补 `--csf-shadow-field` / `--csf-shadow-elevated`。
- TV 列表选中环被替换成纯颜色，导致 `box-shadow` 只写颜色成为无效 CSS → 补 `--csf-shadow-focus-ring`。

---

## 2. 导航与信息架构

**文件**：`layouts/MainLayout.vue`、`layouts/MenuItem.vue`、`router/routes.js`、`pages/overview/`（已删除）

### 2.1 顶部工具栏精简

删除「版本更新 / 帮助文档 / 问题反馈」三个入口，连带清理失效的 import、`openPage` 方法与 `.app-toolbar__link` 样式。

副作用：markdown 渲染链路被 tree-shake，`vendor.js` 从 875.92 KB 降到 833 KB。

### 2.2 修复工具栏右侧溢出

根因：Quasar 的 `.q-toolbar` 自带 `width: 100%`，叠加 `.app-toolbar` 的左右 margin 后溢出 `q-header`（`position: fixed; left: 304px; right: 0`）。
修复：`.app-toolbar { width: auto }`。

### 2.3 移除侧边栏版本号

删除 `.app-brand__badge` 与 `displayVersion`，同步清掉失效的 `computed`、`systemState`、`normalizeDisplayVersion` 引用。

> 注意：eslint-loader 对未使用变量会直接让编译失败，所以这类清理必须一次做完。

### 2.4 品牌改名为 SubHUB

| 位置 | 改动 |
|---|---|
| `MainLayout.vue` | 工具栏 eyebrow + 侧边栏品牌名 |
| `access/login/index.vue`、`setup/index.vue` | 欢迎语 / eyebrow |
| `package.json` | `name` → `subhub-panel`，`description` / `productName` → `SubHUB`（`productName` 即浏览器标签页标题） |
| `package-lock.json` | 包名同步 |
| `quasar.conf.js` | PWA manifest 的 `name` / `description` |

**有意保留未改**（避免破坏外部约定）：

- `constants/ProjectLinks.js` 的 GitHub 链接与原项目致谢原文
- `SettingsPanelExperiment.vue` 里的原项目文档链接
- `BtnDialogExportSetting.vue` 的 `ChineseSubFinderSettings.json`（后端约定的配置文件名）

后端 Go module、`cmd` 目录、Docker 配置均未动。

### 2.5 菜单扁平化

删除「库」父级，电影 / 连续剧提为一级菜单：

```
/library/movies  →  /movies
/library/tvs     →  /tvs
```

route name 保持 `library.movie.list` / `library.tv.list` 不变。`MenuItem.vue` 的 `q-expansion-item` 折叠分支、`defaultOpened` 与 `.menu-expansion*` 样式随之删除（菜单中已无带子项的路由），文件从 101 行降到 62 行。

### 2.6 总览页移除，运行状态并入侧边栏

- `pages/overview/` 整个目录删除（`index.vue` 197 行 + `use-job.js` 28 行，`use-job.js` 自包含无外部引用）。
- 抽屉底部新增 `.app-task` 状态块：状态点 + 「任务运行中 / 待命中」文案 + 「立即运行 / 强制停止」按钮。启停逻辑（`startJobs` / `stopJobs` + `$q.dialog` 确认）从总览页迁入。
- 抽屉改为 flex 列布局，`.app-drawer__menu` 设 `flex: 1; min-height: 0; overflow-y: auto`，让状态块固定在底部。
- 设置页原先的「前往总览停止任务」按钮改为纯文案提示。

> 已知限制：移动端（<880px）抽屉是浮层，状态块需展开菜单才可见。

---

## 3. 圆角整体收小

原先 token 为 `sm 16 / md 22 / lg 28`，偏大且与内层容器不协调。改为 `xs 6 / sm 8 / md 12 / lg 16`。

**14 个文件共 34 处硬编码圆角（4~32px 混用）全部改为 token。**

例外：`BtnUploadMultipleForTv.vue` 的 `4px` 上传区未动（本就小于 `xs`，不该被放大）。

---

## 4. 配置中心（Settings）重构

这是本次改动量最大的部分，6 个面板 + 1 个容器页全部重做。

### 4.1 布局统一

**问题**：6 个面板原本三套体系并存（`q-list` / 自建 `section+article` / 自建 grid），宽度、间距、提示文字样式各不相同，嵌套层级 4~5 层。

**方案**（用户选定：统一视觉规范 + 收敛宽度 + 固定标签列/弹性控件 + 行卡片 + 统一间距），在 `app.scss` 建立全局共享类：

```
.csf-field-group                     分组：多个行卡片叠成区块
  .csf-field-row                     行卡片：统一描边 / 圆角 / 内边距
    .csf-field-row__label            标签列：定宽 168px
      .csf-field-row__title          标题
      .csf-field-row__hint           说明
    .csf-field-row__control          控件列：弹性，上限 360px
      --inline                       开关类控件靠左不撑满
      --split                        双控件横排（数值 + 单位）
  .csf-field-row--stacked            整行堆叠（长说明 / 列表型配置）
  .csf-field-sub                     行内二级分组
```

配套 token：`--csf-field-label-width: 168px`、`--csf-field-control-width: 360px`、`--csf-field-gap`、`--csf-field-row-padding`。

**层级由 4~5 层压到 2 层**（row → label / control）。窄屏（≤768px）自动堆叠为单列。

### 4.2 数据驱动，消除重复模板

| 对象 | 做法 |
|---|---|
| Tab 与分区（`index.vue`） | `tabs` / `tabGroups` 数组 + `v-for` + `<component :is>` |
| LLM 6 个必填字段、3 个运行时字段 | `llmRequiredFields` / `llmRuntimeFields` 配置数组 |
| 7 个字幕供应商卡片 | `supplierCards` 描述数组（含 `fields` / `tips` / `inlineToggle`） |
| 代理协议、字幕格式优先级、编码类型、简繁互转 | 常量映射 → `q-option-group` 的 `options` |

`index.vue` 的 `:deep()` 补丁从 14 处清理到只剩「只读态」与「tab」两类。

### 4.3 标准控件替换（第 1 步，无风险项）

原则：**只换等价标准控件，不动 `csf-field-row` 行级骨架。**

| 原手写结构 | 替换为 | 位置 |
|---|---|---|
| `.csf-field-note`（`--warning` / `--danger`） | `<q-banner dense class="csf-banner">` | Advanced ×4、Experiment ×2 |
| `v-for q-radio` 单选组 | `q-option-group`（`type="radio" inline dense`） | Advanced 字幕格式优先级、Experiment 编码类型 / 简繁互转 |
| 3 个互斥 radio（性能档位） | `q-btn-toggle`（`unelevated rounded dense no-caps`） | Basic |
| 手写 grid + 媒体查询 | `row q-col-gutter-md` + `col-12 col-sm-6 col-md-3/4` | Advanced 代理 / 认证 / 队列 |

`app.scss` 新增三个配套类：

- `.csf-banner` / `--warning` / `--danger`：覆盖 Quasar `q-banner` 默认的 `background:#fff`、`min-height:54px`、`text-body2` 与全局描边。
- `.csf-option-group`：重置 `q-gutter-x-sm` 的 `margin-left: -8px`，改用 `padding-right`。
- `.csf-grid-row`：`margin-right: calc(var(--csf-space-4) * -1)`，抵消 `q-col-gutter` 左侧负边距造成的左右不对称。
- `.csf-seg-toggle`：统一 `q-btn-toggle` 的圆角与描边。

### 4.4 行数变化

| 文件 | 变化 |
|---|---|
| `settings/index.vue` | 400 → 302 |
| `SettingsPanelExperiment.vue` | 478 → 349 |
| `SettingsPanelSubSource.vue` | 386 → 316 |
| `SettingsPanelBasic.vue` | 446 → 413 |
| `SettingsPanelAdvanced.vue` | 475 → 558（+83，队列字段从无样式 `col` 改为明确网格 + 说明文字） |

旧的 `settings-panel-list` / `q-separator spaced inset` / `q-mt-md` / `text-caption` / `sub-source-section` / `llm-settings__field` 等全部清除。

### 4.5 有意保留自写的部分

- **`csf-field-row` 两列定宽布局**：Quasar 2.11.5 **没有** settings-row 标准件，最接近的 `q-item` 其 `--side` 是 `align-items: flex-start; width: auto`，标签列不定宽。硬换只会把 CSS 从 `app.scss` 挪到 `:deep()`，且会丢掉配置中心的对齐秩序。
- **供应商卡片**（SubSource）：`q-expansion-item` 只适合「标题 + 折叠内容」，但这些卡片需要头部常驻 toggle + 多字段网格，折叠后更难用。
- **扫描时机 4 行卡片**（Basic）：radio 与下拉联动，属专用交互，无标准件对应。

---

## 5. 破坏性变更与注意事项

| 项 | 说明 |
|---|---|
| `/library/movies`、`/library/tvs` | **现在 404**，未加 redirect |
| `/overview` | **现在 404**，总览页已删除 |
| 根路径 `/` | 重定向改为 `library.movie.list`（电影页） |
| 后端约定 | 未改动，仍是 `ChineseSubFinderSettings.json`；Go module / Docker 名称未改 |
| 线上联调 | dev server 用 `CSF_BACKEND_BASE_URL=http://10.0.0.15:3035 npm run dev` 代理 `/api`（`http://127.0.0.1:10001`）。**直连线上后端时，写操作会真实作用到线上服务。** |

### 遗留的无引用文件（可择机清理）

`components/VersionUpdateItem.vue`、`layouts/BugReportItem.vue`、`components/Markdown.vue`、`constants/ProjectLinks.js` 的 `PROJECT_HELP_URL`、`utils/common.js` 的 `gotoGithubIssuePage`。

---

## 6. 验证

```bash
cd frontend
npx sass --no-source-map src/css/app.scss /tmp/app-check.css   # SCSS 编译
npx eslint --ext .js,.vue src                                # Lint
npm run build                                                # 生产构建
```

三项全部通过。Node 版本 `v20.20.2`（`~/.nvm/versions/node/v20.20.2/bin`）。

---

## 7. 文件改动清单

```
frontend/package.json                                      |   6 +-
frontend/package-lock.json                                 |   4 +-
frontend/quasar.conf.js                                    |   4 +-
frontend/src/constants/JobConstants.js                     |  12 +-   状态色 → token
frontend/src/css/app.scss                                  | 381 +++-  token 体系 + 共享类
frontend/src/css/quasar.variables.scss                     |   6 +-   注释边界
frontend/src/layouts/BugReportItem.vue                     |   8 +-   token 替换（文件已无引用）
frontend/src/layouts/MainLayout.vue                        | 248 +--   工具栏 / 品牌 / 任务状态块
frontend/src/layouts/MenuItem.vue                          |  63 +-   移除折叠分支
frontend/src/pages/access/login/LoginBgArea.vue            |  24 +-
frontend/src/pages/access/login/index.vue                  |  42 +-
frontend/src/pages/jobs/index.vue                          |   6 +-
frontend/src/pages/library/movies/ListItemMovie.vue        |  22 +-
frontend/src/pages/library/tvs/BtnUploadMultipleForTv.vue  |   4 +-
frontend/src/pages/library/tvs/ListItemTV.vue              |  30 +-
frontend/src/pages/library/tvs/index.vue                   |   6 +-
frontend/src/pages/overview/index.vue                      | 197 ---  已删除
frontend/src/pages/overview/use-job.js                     |  28 --   已删除
frontend/src/pages/settings/FormSubmitArea.vue             |   2 +-
frontend/src/pages/settings/SettingsPanelAdvanced.vue      | 819 +++-
frontend/src/pages/settings/SettingsPanelBasic.vue         | 475 +--
frontend/src/pages/settings/SettingsPanelDevelopment.vue  |  34 +-
frontend/src/pages/settings/SettingsPanelEmby.vue          | 144 +--
frontend/src/pages/settings/SettingsPanelExperiment.vue   | 649 +---
frontend/src/pages/settings/SettingsPanelSubSource.vue     | 430 +--
frontend/src/pages/settings/index.vue                      | 318 +--
frontend/src/pages/setup/index.vue                         |   2 +-
frontend/src/router/routes.js                              |  32 +-   菜单扁平化
```

---

## 8. 后续建议

1. **提交前先补 redirect**：给 `/library/movies`、`/library/tvs`、`/overview` 加路由级重定向，避免旧书签 404。
2. **清理无引用文件**：§5 列出的 5 项。
3. **配置中心第 2 步（`q-item` 化）建议不做**：放弃标签列定宽会明显破坏对齐秩序，收益抵不过代价。
4. **移动端任务状态块**：<880px 时抽屉为浮层，状态块需展开菜单才可见，可考虑在移动端顶栏加一个状态指示。

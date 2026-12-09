# SubHUB（原ChineseSubFinder）

自托管的媒体库字幕管理面板：扫描本地电影/剧集目录，管理外挂字幕与视频内置字幕轨，用 AI 把内置字幕轨翻译成中文字幕，校准时间轴，在线预览，并把结果推送到 Emby。

**本项目不抓取、不下载任何第三方字幕站点的内容。** 字幕只有两个来源：你自己上传的外挂字幕，以及视频文件自带的内置字幕轨。

## 与上游的关系

当前仓库建立在 [ChineseSubFinder](https://github.com/ChineseSubFinder/ChineseSubFinder) 和 [narrator-z/ChineseSubFinder-optimization](https://github.com/narrator-z/ChineseSubFinder-optimization) 的长期工作之上，媒体库扫描、字幕整理、时间轴处理和 WebUI 能力都继承自原项目。

- 上游仓库：[ChineseSubFinder](https://github.com/ChineseSubFinder/ChineseSubFinder) [narrator-z/ChineseSubFinder-optimization](https://github.com/narrator-z/ChineseSubFinder-optimization)
- 当前仓库：[comozen/ChineseSubFinder-optimization](https://github.com/comozen/ChineseSubFinder-optimization)

因为上游已经放弃维护，考虑再三，当前爬取质量实在难以保证日常观影，字幕经常是错误的，`subhub-nocrawl` 分支在保留上述能力的前提下，物理删除了整条字幕爬取链路（整体定位也发生了不同，更偏向字幕管理和翻译）：

- 第三方字幕源的搜索、抓取、自动下载及其回退编排
- 下载队列、任务控制页、字幕源配置
- 通知中心、调试模式与性能监控路由
- 视频锁定、Emby「跳过已观看」
- 镜像同步瘦身：去掉 Chromium、ddddocr、tesseract、xvfb、Subflow

旧配置文件里的未知字段会被直接忽略，可以沿用已有的 `ChineseSubFinderSettings.json`。

## 功能

**媒体库**

- 递归扫描电影/剧集目录并缓存列表，工具栏「更新媒体库」手动重建
- 电影与剧集分开浏览，海报取自本地文件

**字幕管理**

- 每个视频一个字幕列表面板：外挂字幕可预览内容、打开原文件、校时间轴、删除；内置字幕轨可预览内容、AI 翻译
- 手动上传字幕：单集上传、剧集整季上传
- 内置字幕探测：用 ffprobe 只读文件头列出文本型字幕轨（位图字幕 PGS/VobSub 不在其中），按 mtime + size 做进程内缓存；ISO 与 BDMV 直接跳过

**AI 翻译**

- 把视频内置字幕轨导出为 SRT，分批（800 条/批）送 LLM 直译，写回视频同目录的 `<视频名>.zh.srt`
- 全程异步，前端按「导出字幕轨 → 翻译中 第 N/M 批 → 写入文件」显示进度
- 翻译记录页支持中英对照；删除记录不会删除已落盘的译文文件
- 翻译完成后自动刷新 Emby

**时间轴校准**

- 使用 ffsubsync（镜像内置 0.5.0），依赖 ffmpeg/ffprobe

**预览与搜索**

- 视频预览走原文件静态直链；HLS 路由保留为兜底
- 字幕搜索入口：在设置里自填 URL 模板（关键词用 `%s` 占位），只在浏览器里拼外链打开，不抓取

**Emby**

- 连接检测、「推送字幕」全库刷新、上传/删除/翻译后自动刷新

**配置中心**

- 四个页签：媒体库 / 字幕处理 / 连接与集成（网络代理、TMDB、开发者 API Key）/ AI 能力

**外部接口**

- `POST /api/v1/add-job`、`GET /api/v1/job-status`，用设置里的 API Key 鉴权
- 当前只做回执，没有任务队列，`job-status` 恒返回 `job not found`

## Docker 部署

普通用户只需要认一个部署入口：`docker-compose.yaml`（`compose.yaml` 是给自动发现默认文件名的工具留的兼容别名）。

镜像：

```text
ghcr.io/comozen/subhub:latest
```

> compose 文件里的默认镜像仍是上游的 `ghcr.io/morningstar-ski/chinesesubfinder-optimization:latest`，**必须用 `CSF_IMAGE` 覆盖**，否则拉到的不是本分支的版本。

&nbsp;

```bash
cp .env.example .env
# 编辑 .env，把 CSF_IMAGE 改成 ghcr.io/comozen/subhub:latest，并按宿主机填写路径与端口
docker compose -f docker-compose.yaml config
docker compose -f docker-compose.yaml pull
docker compose -f docker-compose.yaml up -d
```

健康检查：

```bash
curl http://127.0.0.1:19035/system-status
```

然后访问 `http://<host>:19035`，首次进入会引导创建管理员账号。

### `.env` 关键项

| 变量 | 说明 |
| --- | --- |
| `CSF_IMAGE` | 镜像地址，本分支用 `ghcr.io/comozen/subhub:latest` |
| `CSF_CONFIG_DIR` | 宿主机配置目录，映射到容器 `/config` |
| `CSF_MEDIA_DIR` | 宿主机影视库根目录，映射到容器 `/media` |
| `CSF_CONTAINER_NAME` / `CSF_HOSTNAME` | 容器名与主机名，默认都是 `chinesesubfinder` |
| `CSF_WEB_PORT` | WebUI 端口，默认 `19035` |
| `CSF_STATIC_PORT` | 静态文件端口，默认 `19037`（目前只是映射，后端未单独监听） |
| `PUID` / `PGID` / `PERMS` / `TZ` / `UMASK` | 容器运行参数；`PERMS=true` 会递归改 `/media` 属主 |

Windows 默认可直接使用：

```dotenv
CSF_CONFIG_DIR=./config
CSF_MEDIA_DIR=./media
CSF_CONTAINER_NAME=chinesesubfinder
CSF_HOSTNAME=chinesesubfinder
```

FnOS / Linux 可改成：

```dotenv
CSF_CONFIG_DIR=./config
CSF_MEDIA_DIR=/vol2/1000/video/link
CSF_CONTAINER_NAME=chinesesubfinder
CSF_HOSTNAME=chinesesubfinder
PUID=999
PGID=901
PERMS=false
```

镜像内已包含：ffmpeg/ffprobe、ffsubsync（`/opt/csf-ocr/bin/ffsubsync`）、内嵌前端产物的 Go 二进制。不需要额外挂浏览器或 OCR 目录。

## 本地开发

后端 `go:embed` 需要 `frontend/dist/spa`，所以第一次要先构建前端：

```bash
cd frontend
npm ci
npm run build
```

前端开发服务器（监听 `127.0.0.1:10001`，代理到后端 `19035`，可用 `CSF_BACKEND_PORT` / `CSF_BACKEND_BASE_URL` 覆盖）：

```bash
cd frontend
npm run dev
```

后端（配置、数据库、日志都落在仓库内的 `devdata/`，不会碰 `~/.config/chinesesubfinder`）：

```bash
scripts/dev-backend.sh              # 启动，默认 19035
scripts/dev-backend.sh --build      # 只编译校验
PORT=19040 scripts/dev-backend.sh   # 换端口
```

校验：

```bash
go build ./...
go vet ./...
go test ./...          # 已知 pkg/calculate_curve_correlation 的浮点精度断言失败，与改动无关
cd frontend && npx eslint --ext .js,.vue ./ && npm run build
```

SQLite 驱动依赖 CGO，编译时需要 `CGO_ENABLED=1` 且 `PATH` 里有 `gcc`（Windows 上例如 MinGW）。

## 构建镜像

```bash
scripts/build-image.sh                    # 只构建 subhub:latest（linux/amd64）
scripts/build-image.sh --push             # 构建后推 ghcr.io/comozen/subhub:latest
scripts/build-image.sh --tag v0.55.5      # 指定 tag
scripts/build-image.sh --platform linux/arm64
```

推送到 GHCR 需要 `write:packages` 权限的 token，并且要在更新 scope 后重新 `docker login ghcr.io`。

从当前源码直接起容器也可以用 `compose.source.yaml`：

```bash
docker compose -f compose.source.yaml up -d --build
```

## 已知限制

- **单视频 Emby 反查当前零命中**：上传/删除/翻译后的自动刷新会退回全库刷新（带 1 分钟防抖），手动「推送字幕」不受影响。
- **导出内置字幕轨要扫描全片**：耗时取决于存储 I/O，NAS 本地约 26 秒，跨网络挂载（如 SMB）可能到分钟级。
- **翻译记录里的源字幕缓存不会自动失效**：视频重新封装后，旧记录对照的仍是老字幕。
- **预览与 API 同源**：共用浏览器每域连接数上限，同时开多个预览可能排队。
- **外部 API 没有任务队列**：`/api/v1/add-job` 只回执，不入队。
- **镜像 `latest` 不会自动更新**：代码改动需要重新执行 `scripts/build-image.sh --push` 才会进入镜像。

## 目录结构

```text
cmd/chinesesubfinder   后端入口
internal/backend       路由与控制器
internal/dao, models   SQLite 存储层
pkg/                   业务包（ffmpeg_helper、sub_translate、sub_timeline_fixer、emby_api、settings 等）
frontend/              Quasar + Vue 3 管理面板
docker/                镜像辅助文件与入口脚本
scripts/               本地开发、构建与验收脚本
docs/                  设计、调研与验收文档
```

## 相关文档

- [内置字幕探测与 AI 翻译相关的实测记录](./docs)
- [Docker 说明（英文旧版）](./docker/readme.md)——其中浏览器缓存、OCR 等描述已随爬取链路一起移除
- [当前仓库 Issues](https://github.com/comozen/ChineseSubFinder-optimization/issues)
- [上游使用文档](https://github.com/ChineseSubFinder/ChineseSubFinder/tree/docs/DesignFile)
- [电影目录结构示例](https://github.com/ChineseSubFinder/ChineseSubFinder/blob/docs/DesignFile/%E7%94%B5%E5%BD%B1%E5%92%8C%E8%BF%9E%E7%BB%AD%E5%89%A7%E7%9B%AE%E5%BD%95%E7%BB%93%E6%9E%84%E7%A4%BA%E4%BE%8B.md)
- [连续剧目录要求](https://github.com/ChineseSubFinder/ChineseSubFinder/blob/docs/DesignFile/%E8%BF%9E%E7%BB%AD%E5%89%A7%E7%9B%AE%E5%BD%95%E7%BB%93%E6%9E%84%E8%A6%81%E6%B1%82.md)

## ⚠️ 免责声明

**在使用本项目之前，请务必仔细阅读并理解本声明。当您拉取代码、部署或使用本项目，即视为您已阅读、理解并同意接受以下全部条款：**

1. **项目定位与非商业用途**
   本项目建立在对上游优秀开源项目的学习与优化之上，仅供个人技术研究、学习交流以及家庭媒体库的自动化管理使用。**严禁将本项目用于任何形式的商业用途、非法盈利或构建公共服务。**

2. **版权与内容声明**
   本项目作为纯技术工具，**本身不提供、不发布、不存储**任何形式的影视资源及字幕文件，也不从任何第三方站点抓取或下载字幕。程序中出现的所有字幕，要么来自用户自行上传，要么来自用户自己的视频文件所内置的字幕轨。用户应自行承担使用这些内容的版权风险，遵守所在国家/地区的版权法律法规，建议仅为已获得合法授权的媒体内容匹配字幕。

3. **第三方服务合规**
   本项目的 AI 翻译能力依赖用户自行配置的第三方模型服务，媒体信息补全依赖 TMDB，字幕推送依赖 Emby。这些服务的所有权及最终解释权归原厂商所有。请使用者遵守各第三方平台的《用户服务协议》及 API 使用规范。因用户滥用接口（如高频并发请求）导致的账号封禁、IP 屏蔽或引发的任何法律纠纷，均由使用者本人自行承担，与本项目及开发者无关。

4. **无担保与责任限制（AS-IS）**
   本项目代码（包括上游继承代码及修改后的代码）按“原样”（AS-IS）提供，没有任何形式的明示或暗示保证（包括但不限于对特定用途的适用性、程序稳定性、数据无损性等）。由于安装、配置、修改或使用本软件而造成的任何直接或间接损失（包括但不限于数据丢失、系统损坏、业务中断或法律纠纷），**当前项目的开发者、贡献者以及上游项目（ChineseSubFinder）的原作者均不承担任何法律及连带责任。**

5. **权益保护**
   如果您是某个第三方服务接口的所有权人，且认为本项目的实现侵犯了您的合法权益或给您的服务器带来了困扰，请通过提交 Issue 告知，我们会在核实后第一时间进行评估并移除相关功能代码。

## License

[Apache License 2.0](LICENSE)

export const PROJECT_REPO_URL = 'https://github.com/comozen/SubHUB';
export const PROJECT_HELP_URL = PROJECT_REPO_URL;
export const PROJECT_DOCKER_DOC_URL = `${PROJECT_REPO_URL}#docker-部署`;
export const PROJECT_ISSUES_URL = `${PROJECT_REPO_URL}/issues`;
export const PROJECT_BUG_TEMPLATE_URL = `${PROJECT_REPO_URL}/issues/new?template=----bug----.md`;

export const PROJECT_UPDATE_MARKDOWN = `
## 鸣谢

当前版本基于 [ChineseSubFinder](https://github.com/ChineseSubFinder/ChineseSubFinder) 持续增强而来，保留对原作者和所有贡献者的感谢。

## 当前版本的主要变化

- 移除字幕站点抓取与下载链路，字幕只来自用户上传的外挂字幕和视频内封字幕轨
- 字幕搜索改为自填 URL 模板，仅在浏览器中打开外部搜索页，不抓取
- 新增统一任务页：AI 翻译与时间轴校准共用，支持查看进度、终止和删除
- AI 翻译：内封字幕轨导出为 SRT 后分批直译，提示词与参数可在配置中心调整
- 时间轴校准默认使用 \`ffsubsync\`，校准前自动备份原字幕
- 视频预览使用内嵌播放器，上传/删除/翻译后自动刷新 Emby 字幕
- 配置中心统一为 媒体库 / 字幕处理 / 连接与集成 / AI 能力 四个页签`;

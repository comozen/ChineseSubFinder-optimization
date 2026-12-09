export const SUB_TYPE_PRIORITY_AUTO = 0;
export const SUB_TYPE_PRIORITY_SRT = 1;
export const SUB_TYPE_PRIORITY_ASS = 2;

export const SUB_TYPE_PRIORITY_NAME_MAP = {
  [SUB_TYPE_PRIORITY_AUTO]: '自动',
  [SUB_TYPE_PRIORITY_SRT]: 'srt',
  [SUB_TYPE_PRIORITY_ASS]: 'ass',
};

export const SUB_NAME_FORMAT_EMBY = 0;
export const SUB_NAME_FORMAT_NORMAL = 1;
export const SUB_NAME_VIDEO = 2;

export const SUB_NAME_FORMAT_NAME_MAP = {
  [SUB_NAME_FORMAT_EMBY]: 'Emby格式',
  [SUB_NAME_FORMAT_NORMAL]: '常规格式',
  [SUB_NAME_VIDEO]: '与视频名称一致',
};

export const DESC_ENCODE_TYPE_UTF8 = 0;
export const DESC_ENCODE_TYPE_GBK = 1;

export const DESC_ENCODE_TYPE_NAME_MAP = {
  [DESC_ENCODE_TYPE_UTF8]: 'UTF-8',
  [DESC_ENCODE_TYPE_GBK]: 'GBK',
};

export const AUTO_CONVERT_LANG_CHS = 0;
export const AUTO_CONVERT_LANG_CHT = 1;

export const AUTO_CONVERT_LANG_NAME_MAP = {
  [AUTO_CONVERT_LANG_CHS]: '转简体',
  [AUTO_CONVERT_LANG_CHT]: '轉繁體',
};

export const PROXY_TYPE_HTTP = 'http';
export const PROXY_TYPE_SOCKS5 = 'socks5';

export const PROXY_TYPE_NAME_MAP = {
  [PROXY_TYPE_HTTP]: 'HTTP',
  [PROXY_TYPE_SOCKS5]: 'SOCKS5',
};

export const VIDEO_TYPE_MOVIE = 0;
export const VIDEO_TYPE_TV = 1;

export const VIDEO_TYPE_NAME_MAP = {
  [VIDEO_TYPE_MOVIE]: '电影',
  [VIDEO_TYPE_TV]: '电视剧',
};

export const AI_PROVIDER_OPENAI = 'openai';
export const AI_PROVIDER_DEEPSEEK = 'deepseek';
export const AI_PROVIDER_CLAUDE = 'claude';
export const AI_PROVIDER_QWEN = 'qwen';
export const AI_PROVIDER_OLLAMA = 'ollama';
export const AI_PROVIDER_CUSTOM = 'custom';

export const AI_PROVIDER_NAME_MAP = {
  [AI_PROVIDER_OPENAI]: 'OpenAI',
  [AI_PROVIDER_DEEPSEEK]: 'DeepSeek',
  [AI_PROVIDER_CLAUDE]: 'Claude',
  [AI_PROVIDER_QWEN]: '通义千问',
  [AI_PROVIDER_OLLAMA]: 'Ollama（本地）',
  [AI_PROVIDER_CUSTOM]: '自定义',
};

// 切换服务商时自动填入的接口地址，自定义需要自己填
export const AI_PROVIDER_BASE_URL_MAP = {
  [AI_PROVIDER_OPENAI]: 'https://api.openai.com/v1',
  [AI_PROVIDER_DEEPSEEK]: 'https://api.deepseek.com/v1',
  [AI_PROVIDER_CLAUDE]: 'https://api.anthropic.com/v1',
  [AI_PROVIDER_QWEN]: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
  [AI_PROVIDER_OLLAMA]: 'http://localhost:11434/v1',
  [AI_PROVIDER_CUSTOM]: '',
};

export const AI_PROVIDER_MODEL_PLACEHOLDER_MAP = {
  [AI_PROVIDER_OPENAI]: 'gpt-4o-mini',
  [AI_PROVIDER_DEEPSEEK]: 'deepseek-chat',
  [AI_PROVIDER_CLAUDE]: 'claude-sonnet-4-20250514',
  [AI_PROVIDER_QWEN]: 'qwen-plus',
  [AI_PROVIDER_OLLAMA]: 'qwen2.5:7b',
  [AI_PROVIDER_CUSTOM]: '',
};

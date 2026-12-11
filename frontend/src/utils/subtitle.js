/**
 * 从文件名中获取第几集
 * @param filename
 * @returns {null|number}
 */
export const getEpisode = (filename) => {
  const episode = filename.match(/s\d+e(\d+)/i);
  if (episode) {
    return parseInt(episode[1], 10);
  }
  // 第x集
  const episode2 = filename.match(/第(\d+)集/i);
  if (episode2) {
    return parseInt(episode2[1], 10);
  }
  return null;
};

/**
 * 弹幕字幕的文件名带 danmu 标记，如 xxx[MgtvID_danmu].ass
 * @param {string} pathOrName 字幕路径、URL 或文件名
 * @returns {boolean}
 */
export const isDanmakuSub = (pathOrName) => /danmu/i.test(String(pathOrName).split(/\/|\\/).pop());

/**
 * 列表中是否存在非弹幕（对白）字幕，用于「已匹配字幕」口径
 * @param {string[]} list 字幕路径或 URL 列表
 * @returns {boolean}
 */
export const hasNonDanmakuSub = (list = []) => list.some((pathOrName) => !isDanmakuSub(pathOrName));

/**
 * 把字幕列表按「外挂字幕 / 外挂弹幕」分组，index 保留在原列表中的位置
 * @param {string[]} urlList
 * @returns {{key: string, label: string, items: {url: string, name: string, index: number}[]}[]}
 */
export const groupSubtitles = (urlList = []) => {
  const groups = [
    { key: 'sub', label: '外挂字幕', items: [] },
    { key: 'danmaku', label: '外挂弹幕', items: [] },
  ];

  urlList.forEach((url, index) => {
    const name = url.split(/\/|\\/).pop();
    groups[isDanmakuSub(name) ? 1 : 0].items.push({ url, name, index });
  });

  return groups.filter((group) => group.items.length > 0);
};

/**
 * 内封字幕轨的展示名：语言 · 编码 · 标题
 * @param {{language: string, codec: string, title: string}} sub
 * @returns {string}
 */
export const embeddedSubName = (sub) => {
  const parts = [sub.language || '未标注语言', sub.codec];
  if (sub.title) {
    parts.push(sub.title);
  }
  return parts.join(' · ');
};

/**
 * 内封字幕轨的完整描述，用于悬停提示
 * @param {{index: number, language: string, codec: string, title: string, is_default: boolean, is_forced: boolean}} sub
 * @returns {string}
 */
export const embeddedSubTitle = (sub) => {
  const flags = [];
  if (sub.is_default) {
    flags.push('默认');
  }
  if (sub.is_forced) {
    flags.push('强制');
  }
  const base = `流 #${sub.index} · ${embeddedSubName(sub)}`;
  return flags.length > 0 ? `${base}（${flags.join('、')}）` : base;
};

/**
 * 列表标记上的语言摘要，去重后最多显示 max 个
 * @param {{language: string}[]} subs
 * @param {number} max
 * @returns {string}
 */
export const embeddedLangSummary = (subs = [], max = 3) => {
  const langs = [...new Set(subs.map((sub) => sub.language || '未标注'))];
  if (langs.length <= max) {
    return langs.join('/');
  }
  return `${langs.slice(0, max).join('/')} +${langs.length - max}`;
};

const parseSrt = (text) => {
  const cues = [];

  text
    .replace(/\r/g, '')
    .split(/\n{2,}/)
    .forEach((block) => {
      const lines = block.split('\n').filter((line) => line.trim() !== '');
      const timeIndex = lines.findIndex((line) => line.includes('-->'));
      if (timeIndex === -1) {
        return;
      }
      const [start, end] = lines[timeIndex].split('-->').map((part) => part.trim().split(' ')[0]);
      cues.push({ start, end, text: lines.slice(timeIndex + 1).join('\n') });
    });

  return cues;
};

const parseAss = (text) => {
  const cues = [];
  let inEvents = false;
  let format = null;

  text
    .replace(/\r/g, '')
    .split('\n')
    .forEach((line) => {
      const trimmed = line.trim();
      if (trimmed.startsWith('[')) {
        inEvents = /^\[events\]$/i.test(trimmed);
        return;
      }
      if (inEvents === false) {
        return;
      }
      if (/^Format:/i.test(trimmed)) {
        format = trimmed
          .replace(/^Format:\s*/i, '')
          .split(',')
          .map((field) => field.trim().toLowerCase());
        return;
      }
      if (/^Dialogue:/i.test(trimmed) === false || format === null) {
        return;
      }

      const parts = trimmed.replace(/^Dialogue:\s*/i, '').split(',');
      const head = parts.slice(0, format.length - 1);
      const rawText = parts.slice(format.length - 1).join(',');
      const text2 = rawText
        .replace(/\{[^}]*\}/g, '')
        .replace(/\\[Nn]/g, '\n')
        .replace(/\\h/g, ' ');

      cues.push({ start: head[format.indexOf('start')], end: head[format.indexOf('end')], text: text2 });
    });

  return cues;
};

/**
 * 解析字幕文本，只取时间轴与文字内容（不还原 ASS 样式）
 * @param {string} text 字幕文件内容
 * @param {string} name 文件名，用于判断格式
 * @returns {{start: string, end: string, text: string}[]}
 */
export const parseSubtitle = (text, name = '') => {
  if (/\.(ass|ssa)$/i.test(name) || /\[events\]/i.test(text)) {
    return parseAss(text);
  }
  return parseSrt(text);
};

/**
 * 字幕文件常见 UTF-8 与 GBK 两种编码，先按 UTF-8 严格解码，失败再退回 GBK
 * @param {ArrayBuffer} buffer
 * @returns {string}
 */
export const decodeSubtitle = (buffer) => {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(buffer).replace(/^\uFEFF/, '');
  } catch {
    return new TextDecoder('gbk').decode(buffer);
  }
};

/**
 * 把字幕时间轴（hh:mm:ss,mmm 或 h:mm:ss.cc）转成秒
 * @param {string} value
 * @returns {number}
 */
export const subTimeToSeconds = (value) => {
  const parts = String(value).trim().replace(',', '.').split(':');
  const [hour, minute, second] = parts.length === 3 ? parts : [0, ...parts];
  return Number(hour) * 3600 + Number(minute) * 60 + Number(second);
};

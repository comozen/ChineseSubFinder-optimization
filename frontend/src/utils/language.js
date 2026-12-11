/**
 * ISO 639 语言代码到中文名的映射，用于任务等处的语言展示
 */
export const LANG_NAME_MAP = {
  eng: '英语',
  chi: '中文',
  zho: '中文',
  zh: '中文',
  jpn: '日语',
  kor: '韩语',
  fra: '法语',
  fre: '法语',
  deu: '德语',
  ger: '德语',
  spa: '西班牙语',
  rus: '俄语',
  ita: '意大利语',
  por: '葡萄牙语',
  ara: '阿拉伯语',
  tha: '泰语',
  vie: '越南语',
  nld: '荷兰语',
  dut: '荷兰语',
  pol: '波兰语',
  tur: '土耳其语',
  hin: '印地语',
  ind: '印尼语',
  swe: '瑞典语',
  dan: '丹麦语',
  fin: '芬兰语',
  nor: '挪威语',
  ces: '捷克语',
  cze: '捷克语',
  hun: '匈牙利语',
  ron: '罗马尼亚语',
  rum: '罗马尼亚语',
  ell: '希腊语',
  gre: '希腊语',
  heb: '希伯来语',
  ukr: '乌克兰语',
};

/**
 * 语言代码转可读名，未知或缺失时给出兜底文案
 * @param {string} code
 * @returns {string}
 */
export const langName = (code) => LANG_NAME_MAP[String(code ?? '').toLowerCase()] ?? (code || '未标注');

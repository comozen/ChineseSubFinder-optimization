import { PROJECT_BUG_TEMPLATE_URL } from 'src/constants/ProjectLinks';

export const deepCopy = (obj) => JSON.parse(JSON.stringify(obj));

export const gotoGithubIssuePage = () => {
  window.open(PROJECT_BUG_TEMPLATE_URL, '_blank');
};

export const isImdbId = (str) => {
  if (!str) return false;
  if (str === 'tt00000') return false;
  return /^tt\d{7,8}$/.test(str);
};

/**
 * 从媒体文件名或路径里取正片名：第一个 '.' 之前通常就是完整片名
 * （如「希望.WEB-DL.2160p.mkv」→「希望」），取不到时回退到去掉目录的文件名
 * @param {string} pathOrName 文件路径或文件名
 * @returns {string}
 */
export const getMediaTitle = (pathOrName) => {
  const baseName = String(pathOrName ?? '')
    .split(/\/|\\/)
    .pop();
  return baseName.split('.')[0] || baseName;
};

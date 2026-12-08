export const JOB_STATUS_PENDING = 0;
export const JOB_STATUS_IN_PROGRESS = 1;
export const JOB_STATUS_FAILED = 2;
export const JOB_STATUS_COMPLETED = 3;
export const JOB_STATUS_DOWNLOADING = 4;
export const JOB_STATUS_IGNORE = 5;

export const JOB_STATUS_MAP = {
  [JOB_STATUS_PENDING]: '等待下载',
  [JOB_STATUS_IN_PROGRESS]: '处理中',
  [JOB_STATUS_FAILED]: '失败',
  [JOB_STATUS_COMPLETED]: '已完成',
  [JOB_STATUS_DOWNLOADING]: '下载中',
  [JOB_STATUS_IGNORE]: '忽略',
};

export const JOB_STATUS_COLOR_MAP = {
  [JOB_STATUS_PENDING]: 'var(--csf-text-subtle)',
  [JOB_STATUS_IN_PROGRESS]: 'var(--csf-primary)',
  [JOB_STATUS_COMPLETED]: 'var(--csf-success)',
  [JOB_STATUS_FAILED]: 'var(--csf-negative)',
  [JOB_STATUS_DOWNLOADING]: 'var(--csf-primary)',
  [JOB_STATUS_IGNORE]: 'var(--csf-warning)',
};

export const JOB_STATUS_OPTIONS = Object.keys(JOB_STATUS_MAP).map((k) => ({
  label: JOB_STATUS_MAP[k],
  value: parseInt(k, 10),
}));

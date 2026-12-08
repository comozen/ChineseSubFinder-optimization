<template>
  <div class="csf-field-group">
    <!-- 字幕源地址与限额 -->
    <div class="csf-field-row csf-field-row--stacked">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">字幕源地址与限额</div>
        <div class="csf-field-row__hint">统一维护各字幕源的根地址和每日限额。</div>
      </div>
      <div class="csf-field-row__control">
        <div class="provider-list">
          <div v-for="item in visibleSuppliers" :key="item.name" class="provider-row">
            <div class="provider-row__meta">
              <div class="provider-row__name">{{ item.name }}</div>
              <div class="provider-row__url">{{ item.root_url }}</div>
              <div v-if="item.name !== 'csf'" class="provider-row__limit">
                每日下载限制：{{ item.daily_download_limit }}
              </div>
            </div>
            <edit-sub-source-btn-dialog :data="item" @update="(data) => handleSubSourceUpdate(item, data)" />
          </div>
        </div>
      </div>
    </div>

    <!-- 供应商配置 -->
    <div class="csf-field-row csf-field-row--stacked">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">供应商配置</div>
        <div class="csf-field-row__hint">每个源在同一块里完成启用和凭据填写。</div>
      </div>
      <div class="csf-field-row__control">
        <div class="supplier-list">
          <div v-for="supplier in visibleSupplierCards" :key="supplier.key" class="supplier-card">
            <div class="supplier-card__head">
              <div class="supplier-card__heading">
                <div class="supplier-card__title-row">
                  <div class="supplier-card__title">{{ supplier.title }}</div>
                  <span v-if="supplier.link" class="supplier-card__link">{{ supplier.link }}</span>
                </div>
                <div v-if="supplier.caption" class="supplier-card__caption">{{ supplier.caption }}</div>
              </div>
              <q-toggle v-if="supplier.enabledKey" v-model="form[supplier.key].enabled" color="primary" />
            </div>

            <ul v-if="supplier.tips?.length" class="supplier-card__tips">
              <li v-for="(tip, i) in supplier.tips" :key="i">{{ tip }}</li>
            </ul>

            <div v-if="supplier.fields?.length" class="supplier-card__fields">
              <q-input
                v-for="field in supplier.fields"
                :key="field.key"
                v-model="form[supplier.key][field.key]"
                :disable="field.dependsOnEnabled && !form[supplier.key].enabled"
                :type="field.type || 'text'"
                standout
                dense
                stack-label
                :label="field.label"
              />
            </div>

            <div v-if="supplier.inlineToggle" class="supplier-card__inline">
              <div class="supplier-card__inline-copy">
                <div class="supplier-card__inline-title">{{ supplier.inlineToggle.title }}</div>
                <div class="supplier-card__inline-caption">{{ supplier.inlineToggle.caption }}</div>
              </div>
              <q-toggle v-model="form[supplier.key][supplier.inlineToggle.key]" color="primary" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { toRefs } from '@vueuse/core';
import EditSubSourceBtnDialog from 'pages/settings/BtnDialogEditSubSource';
import { formModel } from 'pages/settings/use-settings';

const { subtitle_sources: form } = toRefs(formModel);
const hiddenSupplierNames = new Set(['a4k', 'zimuku']);

const visibleSuppliers = computed(() =>
  Object.values(formModel.advanced_settings?.suppliers_settings ?? {}).filter(
    (item) => item && !hiddenSupplierNames.has(item.name)
  )
);

// 供应商卡片：统一描述，避免 7 段重复模板
const supplierCards = [
  {
    key: 'assrt_settings',
    title: 'Assrt',
    link: 'https://assrt.net/api/doc',
    caption: '注册：https://assrt.net/user/register.xml，用户面板：https://assrt.net/usercp.php',
    enabledKey: 'enabled',
    tips: ['普通用户接口频率较低，建议按需开启。', '保存后立即生效，无需重启程序或容器。', '不使用时直接关闭即可。'],
    fields: [{ key: 'token', label: 'Assrt API Token', dependsOnEnabled: true }],
  },
  {
    key: 'subdl_settings',
    title: 'SubDL',
    link: 'https://subdl.com/api-doc',
    caption: '默认关闭，启用后按现有逻辑参与字幕检索。',
    enabledKey: 'enabled',
    fields: [{ key: 'key', label: 'SubDL ApiKey', dependsOnEnabled: true }],
  },
  {
    key: 'opensubtitles_settings',
    title: 'OpenSubtitles',
    caption: '同一块内配置启用状态、API key、用户名和密码。',
    enabledKey: 'enabled',
    fields: [
      { key: 'api_key', label: 'API key', dependsOnEnabled: true },
      { key: 'username', label: '用户名', dependsOnEnabled: true },
      { key: 'password', label: '密码', type: 'password', dependsOnEnabled: true },
    ],
  },
  {
    key: 'tvsubtitles_settings',
    title: 'TVsubtitles',
    enabledKey: 'enabled',
  },
  {
    key: 'moviesubtitles_settings',
    title: 'Moviesubtitles',
    caption: '当前仍建议按需启用。',
    enabledKey: 'enabled',
  },
  {
    key: 'subhd_settings',
    title: 'SubHD',
    enabledKey: 'enabled',
  },
  {
    key: 'subtitlecat_settings',
    title: 'SubtitleCat',
    caption: '英文字幕下载回退默认保留；这里仅控制中文字幕远端翻译回退。',
    inlineToggle: {
      key: 'enable_translated_chinese_fallback',
      title: '中文字幕远端翻译回退',
      caption: '默认关闭，需要用户显式确认后再启用。',
    },
  },
];

const visibleSupplierCards = computed(() => supplierCards.filter((item) => form.value?.[item.key]));

const handleSubSourceUpdate = (item, data) => {
  formModel.advanced_settings.suppliers_settings[item.name].root_url = data.url;
  formModel.advanced_settings.suppliers_settings[item.name].daily_download_limit = data.dailyLimit;
};
</script>

<style scoped lang="scss">
/* 字幕源列表 */
.provider-list,
.supplier-list {
  display: grid;
  gap: var(--csf-space-3);
  width: 100%;
}

.provider-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--csf-space-4);
  padding: var(--csf-space-3) var(--csf-space-4);
  border: 1px solid var(--csf-border-faint);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-surface);
}

.provider-row__meta {
  min-width: 0;
  display: grid;
  gap: var(--csf-space-1);
}

.provider-row__name {
  font-size: 14px;
  font-weight: 600;
  color: var(--csf-text);
}

.provider-row__url,
.provider-row__limit {
  font-size: 12px;
  color: var(--csf-text-muted);
  word-break: break-all;
}

/* 供应商卡片 */
.supplier-card {
  display: grid;
  gap: var(--csf-space-3);
  padding: var(--csf-space-4);
  border: 1px solid var(--csf-border-faint);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-surface);
}

.supplier-card__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--csf-space-4);
}

.supplier-card__heading {
  min-width: 0;
  display: grid;
  gap: var(--csf-space-1);
}

.supplier-card__title-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--csf-space-2);
  align-items: center;
}

.supplier-card__title {
  font-size: 14px;
  font-weight: 600;
  color: var(--csf-text);
}

.supplier-card__link {
  font-size: 12px;
  color: var(--csf-text-subtle);
  word-break: break-all;
}

.supplier-card__caption {
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
}

.supplier-card__tips {
  margin: 0;
  padding-left: var(--csf-space-5);
  display: grid;
  gap: var(--csf-space-1);
  color: var(--csf-text-muted);
  font-size: 12px;
  line-height: 1.5;
}

.supplier-card__fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--csf-space-3);
}

/* 三个字段时，最后一个独占整行 */
.supplier-card__fields > :nth-child(odd):last-child {
  grid-column: 1 / -1;
}

.supplier-card__inline {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--csf-space-4);
  padding: var(--csf-space-3) var(--csf-space-4);
  border-radius: var(--csf-radius-xs);
  background: var(--csf-surface-muted);
}

.supplier-card__inline-copy {
  display: grid;
  gap: var(--csf-space-1);
  min-width: 0;
}

.supplier-card__inline-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--csf-text);
}

.supplier-card__inline-caption {
  font-size: 12px;
  color: var(--csf-text-muted);
}

@media (max-width: 768px) {
  .provider-row,
  .supplier-card__head,
  .supplier-card__inline {
    flex-direction: column;
    align-items: flex-start;
  }

  .supplier-card__fields {
    grid-template-columns: minmax(0, 1fr);
  }

  .supplier-card__fields > :nth-child(odd):last-child {
    grid-column: auto;
  }
}
</style>

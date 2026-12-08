<template>
  <q-page class="page-shell settings-page">
    <div class="section-stack">
      <section v-if="isSettingsLoaded" class="settings-shell">
        <q-tabs v-model="tab" dense no-caps align="left" class="settings-tabs app-surface">
          <q-tab v-for="item in tabs" :key="item.name" :name="item.name" :label="item.label" :icon="item.icon" />
        </q-tabs>

        <q-card flat :class="['settings-shell__card', 'app-surface', { 'settings-shell__card--locked': isJobRunning }]">
          <q-form @submit="submitAll" class="settings-shell__form">
            <q-tab-panels
              v-model="tab"
              animated
              class="settings-panels"
              :class="{ disabled: isJobRunning }"
              :style="{ pointerEvents: isJobRunning ? 'none' : 'default' }"
            >
              <q-tab-panel v-for="group in tabGroups" :key="group.name" :name="group.name">
                <div class="settings-section-stack">
                  <section v-for="section in group.sections" :key="section.title" class="settings-section">
                    <div class="settings-section__header">
                      <h2 class="settings-section__title">
                        <q-icon v-if="section.icon" :name="section.icon" class="settings-section__icon" />
                        <span>{{ section.title }}</span>
                      </h2>
                      <p class="settings-section__subtitle">{{ section.subtitle }}</p>
                    </div>
                    <div class="settings-section__body">
                      <component :is="section.component" />
                    </div>
                  </section>
                </div>
              </q-tab-panel>
            </q-tab-panels>

            <form-submit-area />
          </q-form>
        </q-card>
      </section>
    </div>
  </q-page>
</template>

<script setup>
import { computed, ref } from 'vue';
import BasicSettings from 'pages/settings/SettingsPanelBasic';
import AdvancedSettings from 'pages/settings/SettingsPanelAdvanced';
import EmbySettings from 'pages/settings/SettingsPanelEmby';
import DevelopmentSettings from 'pages/settings/SettingsPanelDevelopment';
import { formModel, submitAll, useSettings } from 'pages/settings/use-settings';
import { isJobRunning } from 'src/store/systemState';
import ExperimentSettings from 'pages/settings/SettingsPanelExperiment';
import FormSubmitArea from 'pages/settings/FormSubmitArea';
import SubSourceSettings from 'pages/settings/SettingsPanelSubSource';

const tab = ref('library');

const isSettingsLoaded = computed(() => Object.keys(formModel).length);

// Tab 与分区统一描述，避免 4 段重复模板
const tabs = [
  { name: 'library', label: '影视库', icon: 'folder' },
  { name: 'providers', label: '字幕策略', icon: 'subtitles' },
  { name: 'runtime', label: '下载规则', icon: 'download' },
  { name: 'system', label: '扩展与维护', icon: 'extension' },
];

const tabGroups = [
  {
    name: 'library',
    sections: [
      {
        title: '影视库路径',
        subtitle: '管理电影、剧集目录，以及扫描周期和基础并发设置。',
        icon: 'folder_open',
        component: BasicSettings,
      },
      {
        title: 'Emby 同步',
        subtitle: '集中管理 Emby 连接、同步方式和媒体服务器联动行为。',
        icon: 'tv',
        component: EmbySettings,
      },
    ],
  },
  {
    name: 'providers',
    sections: [
      {
        title: '字幕源与回退',
        subtitle: '统一管理字幕供应商、下载顺序和显式回退开关。',
        icon: 'cloud_download',
        component: SubSourceSettings,
      },
    ],
  },
  {
    name: 'runtime',
    sections: [
      {
        title: '下载规则与网络',
        subtitle: '统一管理代理、任务队列、字幕命名、时间轴和 TMDB 配置。',
        icon: 'tune',
        component: AdvancedSettings,
      },
    ],
  },
  {
    name: 'system',
    sections: [
      {
        title: '扩展能力',
        subtitle: '集中放置浏览器、LLM 回退、编码转换和开放接口等扩展项。',
        icon: 'extension',
        component: ExperimentSettings,
      },
      {
        title: '通知与维护',
        subtitle: '保留异常通知和维护相关选项，避免和核心配置混在一起。',
        icon: 'notifications',
        component: DevelopmentSettings,
      },
    ],
  },
];

useSettings();
</script>

<style scoped lang="scss">
.settings-shell {
  display: grid;
  gap: var(--csf-space-3);
  min-width: 0;
}

.settings-shell__card {
  box-sizing: border-box;
  width: min(100%, 1100px);
  min-width: 0;
  padding: var(--csf-space-5);
}

.settings-shell__card--locked {
  box-shadow: var(--csf-shadow-float);
}

.settings-tabs {
  box-sizing: border-box;
  width: min(100%, 1100px);
  min-width: 0;
  padding: var(--csf-space-3) var(--csf-space-4);
  overflow: hidden;
}

.settings-tabs :deep(.q-tab__indicator),
.settings-tabs :deep(.q-tabs__indicator) {
  display: none !important;
}

.settings-tabs :deep(.q-tabs__arrow) {
  display: none !important;
}

/* 标签间距交给内层 flex 容器；放不下时换行，避免溢出触发滚动 */
.settings-tabs :deep(.q-tabs__content) {
  flex-wrap: wrap;
  gap: var(--csf-space-2);
}

.settings-tabs :deep(.q-tab) {
  min-width: 0;
  min-height: 40px;
  padding: 0 var(--csf-space-4);
  border-radius: var(--csf-radius-sm);
  color: var(--csf-text-secondary);
}

.settings-tabs :deep(.q-tab:hover) {
  color: var(--csf-text);
}

/* 悬停只变文字色：Quasar 默认会铺一层 15% 遮罩，在标签栏里读起来像多套了一层框 */
.settings-tabs :deep(.q-tab:hover > .q-focus-helper) {
  opacity: 0;
}

.settings-tabs :deep(.q-tab--active) {
  color: var(--csf-primary);
  background: var(--csf-primary-soft);
}

/* 图标与文字居中：Quasar 会给图标后的文字额外加 8px padding，与图标自身的
   margin 叠加成 16px，导致整组看起来偏位；这里统一成 gap + 图标自身垂直居中。 */
.settings-tabs :deep(.q-tab__content) {
  gap: var(--csf-space-2);
}

.settings-tabs :deep(.q-tab__content--inline .q-tab__icon + .q-tab__label) {
  padding-left: 0;
}

.settings-tabs :deep(.q-tab__icon) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: auto;
  height: auto;
  margin: 0;
  font-size: 18px;
  line-height: 1;
}

.settings-tabs :deep(.q-tab__label) {
  font-size: 14px;
  font-weight: 600;
  line-height: 1;
}

.settings-shell__form {
  display: grid;
  gap: var(--csf-space-4);
  min-width: 0;
}

/* 不能加圆角：.q-panel-parent 自带 overflow: hidden，圆角会把贴边的分区标题切掉 */
.settings-panels {
  position: relative;
  min-width: 0;
  background: transparent;
}

.settings-panels :deep(.q-tab-panel) {
  padding: 0;
}

/* 只读态：保持原样可读，仅禁用交互 */
.settings-panels.disabled :deep(.disabled),
.settings-panels.disabled :deep([disabled]) {
  opacity: 1 !important;
}

.settings-panels.disabled :deep(.q-field--disabled .q-field__control),
.settings-panels.disabled :deep(.q-field__control[aria-disabled='true']) {
  background: var(--csf-surface-muted) !important;
  box-shadow: var(--csf-shadow-inset-faint) !important;
}

.settings-panels.disabled :deep(.q-field__native),
.settings-panels.disabled :deep(.q-field__input),
.settings-panels.disabled :deep(.q-field__label),
.settings-panels.disabled :deep(.q-item__label),
.settings-panels.disabled :deep(.q-tab__label) {
  color: var(--csf-text-subtle) !important;
}

/* 分区：不套框，层级只靠标题与间距表达 */
.settings-section-stack {
  display: grid;
  gap: var(--csf-space-8);
  min-width: 0;
}

.settings-section {
  display: grid;
  gap: var(--csf-space-4);
  min-width: 0;
}

.settings-section__header {
  min-width: 0;
}

.settings-section__title {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  line-height: 1.3;
  color: var(--csf-text);
}

.settings-section__icon {
  flex: none;
  font-size: 18px;
  color: var(--csf-primary);
}

.settings-section__subtitle {
  margin: var(--csf-space-1) 0 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--csf-text-muted);
}

.settings-section__body {
  min-width: 0;
}

@media (max-width: 599px) {
  .settings-shell__card {
    padding: var(--csf-space-4);
  }

  .settings-tabs :deep(.q-tab) {
    flex: 1 1 auto;
    min-height: 40px;
    padding: 0 var(--csf-space-2);
  }

  .settings-tabs :deep(.q-tab__label) {
    font-size: 13px;
  }

  .settings-tabs :deep(.q-tab__icon) {
    font-size: 16px;
  }
}
</style>

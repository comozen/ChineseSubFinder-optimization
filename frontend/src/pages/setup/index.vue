<template>
  <q-layout view="lHh Lpr fff" class="setup-layout">
    <q-page-container>
      <q-page class="setup-page">
        <login-bg-area />

        <div class="setup-shell">
          <header class="setup-brand">
            <div class="setup-brand__mark">
              <img src="icons/logo.png" alt="SubHUB" class="setup-brand__logo" />
            </div>
            <div class="setup-brand__text">
              <div class="setup-brand__eyebrow">SubHUB</div>
              <h1 class="setup-brand__title">初始化设置</h1>
            </div>
          </header>

          <section class="setup-panel">
            <q-stepper v-model="step" ref="stepper" animated vertical flat class="setup-stepper">
              <q-step name="1" prefix="1" :done="step != '1'" title="创建管理账号" caption="用于登录管理后台">
                <admin-account-form ref="adminAccountForm" />
              </q-step>

              <q-step
                name="2"
                prefix="2"
                :done="step != '1' && step != '2'"
                title="电影、剧集目录设置"
                caption="扫描本地媒体文件"
              >
                <scan-folder-form ref="scanFolderForm" />
              </q-step>

              <q-step name="3" prefix="3" :done="step == '31'" title="选择媒体服务器" caption="可选，用于字幕变更通知">
                <q-form class="q-gutter-md">
                  <select-media-server-form />
                </q-form>
              </q-step>

              <q-step
                v-if="isMediaServerSelected"
                name="31"
                prefix="4"
                :title="`${mediaServerName}设置`"
                caption="填写地址与 API key"
              >
                <q-form class="q-gutter-md">
                  <media-server-setup-form ref="mediaServerSettingForm" />
                </q-form>
              </q-step>

              <template v-slot:navigation>
                <q-stepper-navigation class="setup-nav">
                  <q-btn
                    v-if="step != '1'"
                    flat
                    @click="$refs.stepper.previous()"
                    label="上一步"
                    class="csf-btn-ghost"
                  />
                  <q-btn v-if="showSubmitButton" @click="submit" :loading="submitting" color="primary" label="完成" />
                  <q-btn v-else @click="nextStep" color="primary" label="下一步" />
                </q-stepper-navigation>
              </template>
            </q-stepper>
          </section>

          <p class="setup-footnote">初始化完成后将跳转到登录页。</p>
        </div>
      </q-page>
    </q-page-container>
  </q-layout>
</template>

<script setup>
import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import CommonApi from 'src/api/CommonApi';
import { SystemMessage } from 'src/utils/message';
import AdminAccountForm from 'pages/setup/AdminAccountForm';
import ScanFolderForm from 'pages/setup/ScanFolderForm';
import { templateRef } from '@vueuse/core';
import SelectMediaServerForm from 'pages/setup/SelectMediaServerForm';
import { setupState, useSetup } from 'pages/setup/use-setup';
import MediaServerSetupForm from 'pages/setup/MediaServerSetupForm';
import LoginBgArea from 'pages/access/login/LoginBgArea';
import { deepCopy } from 'src/utils/common';
import { getInfo, isRunningInDocker } from 'src/store/systemState';
import { SUB_NAME_FORMAT_EMBY, SUB_NAME_FORMAT_NORMAL } from 'src/constants/SettingConstants';
import { useAppStatusLoading } from 'src/composables/use-app-status-loading';
import { Dialog } from 'quasar';

useSetup();
const { startLoading } = useAppStatusLoading();

const router = useRouter();
const step = ref('1');

const isMediaServerSelected = computed(
  () => setupState.form.mediaServer === 'emby' || setupState.form.mediaServer === 'jellyfin'
);
const mediaServerName = computed(() => (setupState.form.mediaServer === 'jellyfin' ? 'Jellyfin' : 'Emby'));

const userForm = templateRef('adminAccountForm');
const folderForm = templateRef('scanFolderForm');
const mediaServerSettingForm = templateRef('mediaServerSettingForm');
const stepper = ref(null);
const submitting = ref(false);

const nextStep = async () => {
  let isValid = true;
  if (step.value === '1') {
    isValid = await userForm.value.$refs.form.validate();
  }
  if (step.value === '2') {
    isValid = await folderForm.value.$refs.form.validate();
  }
  if (!isValid) return;
  stepper.value.next();
};

const showSubmitButton = computed(() => {
  if (isMediaServerSelected.value) {
    return step.value === '31';
  }
  return step.value === '3';
});

const submit = async () => {
  if (isRunningInDocker.value) {
    // 检测电影和剧集目录是否以 /media 开头
    const isMovieStartsWithMedia = setupState.form.movieFolder.every((item) => item.startsWith('/media'));
    const isSeriesStartsWithMedia = setupState.form.seriesFolder.every((item) => item.startsWith('/media'));
    if (!isMovieStartsWithMedia || !isSeriesStartsWithMedia) {
      Dialog.create({
        title: '请修改相关配置后继续',
        html: true,
        message:
          '软件运行在Docker中，请将电影和剧集目录修改为 <b>/media</b> 下的目录，否则可能会因为权限问题导致无法正确的加载媒体库',
        persistent: true,
        ok: '确定',
      });
      return;
    }
  }

  let isValid = true;
  if (isMediaServerSelected.value) {
    isValid = await mediaServerSettingForm.value.$refs.form.validate();
  }
  if (!isValid) return;
  submitting.value = true;
  const formData = deepCopy(setupState.defaultSettings);
  formData.user_info = {
    username: setupState.form.username,
    password: setupState.form.password,
  };
  formData.common_settings = {
    ...formData.common_settings,
    movie_paths: setupState.form.movieFolder,
    series_paths: setupState.form.seriesFolder,
  };
  if (isMediaServerSelected.value) {
    formData.media_server_settings = {
      ...formData.media_server_settings,
      kind: setupState.form.mediaServer,
      enable: true,
      address_url: setupState.form.mediaServerConfig.url,
      api_key: setupState.form.mediaServerConfig.apiKey,
      max_request_video_number: setupState.form.mediaServerConfig.limitCount,
    };
  }
  formData.advanced_settings.sub_name_formatter =
    setupState.form.mediaServer === 'emby' ? SUB_NAME_FORMAT_EMBY : SUB_NAME_FORMAT_NORMAL;
  const [, err] = await CommonApi.setup({
    settings: formData,
  });
  submitting.value = false;
  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }
  SystemMessage.success('初始化完成');
  await getInfo();
  startLoading();
  router.push('/access/login');
};
</script>

<style scoped lang="scss">
.setup-layout,
.setup-page {
  min-height: 100vh;
}

.setup-page {
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: clamp(24px, 8vh, 72px) 24px 40px;
}

.setup-shell {
  display: grid;
  gap: var(--csf-space-5);
  width: min(100%, 720px);
  min-width: 0;
}

/* 品牌区与登录页保持同一套视觉语言 */
.setup-brand {
  display: flex;
  align-items: flex-start;
  gap: var(--csf-space-4);
  min-width: 0;
}

.setup-brand__mark {
  display: grid;
  flex: none;
  width: 64px;
  height: 64px;
  place-items: center;
  border-radius: var(--csf-radius-md);
  background: var(--csf-bg-elevated);
  box-shadow: var(--csf-shadow-inset);
}

.setup-brand__logo {
  width: 40px;
  height: 40px;
  object-fit: contain;
}

.setup-brand__text {
  min-width: 0;
}

.setup-brand__eyebrow {
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--csf-text-subtle);
}

.setup-brand__title {
  margin: var(--csf-space-1) 0 0;
  font-size: 30px;
  font-weight: 700;
  line-height: 1.15;
  color: var(--csf-text);
}

.setup-panel {
  padding: var(--csf-space-6) var(--csf-space-8);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-lg);
  background: var(--csf-surface-soft);
  box-shadow: var(--csf-shadow-dialog);
  backdrop-filter: blur(20px);
  min-width: 0;
}

/* 步骤组件融进面板：去掉默认底色，只保留步骤与内容 */
.setup-stepper {
  background: transparent;
}

.setup-stepper :deep(.q-stepper__header) {
  margin: 0;
}

.setup-stepper :deep(.q-stepper__step) {
  padding: 0;
}

.setup-stepper :deep(.q-stepper__tab) {
  padding: var(--csf-space-2) 0;
  min-height: 56px;
}

.setup-stepper :deep(.q-stepper__dot) {
  width: 30px;
  height: 30px;
  border: 1px solid var(--csf-border);
  background: var(--csf-bg-muted);
  color: var(--csf-text);
  box-shadow: var(--csf-shadow-inset);
  font-size: 13px;
  font-weight: 700;
}

/* Quasar 默认把圆点内容（数字/图标）强制成白色，这里改回跟随圆点文字色 */
.setup-stepper :deep(.q-stepper__dot span) {
  color: inherit;
}

.setup-stepper :deep(.q-stepper__dot .q-icon) {
  font-size: 16px;
}

.setup-stepper :deep(.q-stepper__tab--active .q-stepper__dot) {
  border-color: var(--csf-primary-ring);
  background: var(--csf-primary-soft-strong);
  color: var(--csf-primary);
}

.setup-stepper :deep(.q-stepper__tab--done .q-stepper__dot) {
  border-color: transparent;
  background: var(--csf-success-soft);
  color: var(--csf-success-text);
}

.setup-stepper :deep(.q-stepper__title) {
  font-size: 15px;
  font-weight: 600;
  color: var(--csf-text);
}

.setup-stepper :deep(.q-stepper__caption) {
  font-size: 12px;
  color: var(--csf-text-muted);
}

.setup-stepper :deep(.q-stepper__nav) {
  padding: var(--csf-space-2) 0 0;
}

.setup-nav {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: var(--csf-space-2);
  padding: 0;
}

.setup-footnote {
  margin: 0;
  text-align: center;
  font-size: 12px;
  color: var(--csf-text-subtle);
}

@media (max-width: 599px) {
  .setup-page {
    padding: 24px 16px 32px;
  }

  .setup-shell {
    gap: var(--csf-space-4);
  }

  .setup-brand {
    gap: var(--csf-space-3);
  }

  .setup-brand__mark {
    width: 52px;
    height: 52px;
  }

  .setup-brand__logo {
    width: 32px;
    height: 32px;
  }

  .setup-brand__title {
    font-size: 24px;
  }

  .setup-panel {
    padding: var(--csf-space-4) var(--csf-space-4);
  }

  /* 窄屏导航纵向排布，主操作在上且占满宽度 */
  .setup-nav {
    display: grid;
    gap: var(--csf-space-2);
  }

  .setup-nav .q-btn {
    width: 100%;
    margin-left: 0 !important;
  }

  .setup-nav .csf-btn-ghost {
    order: 2;
  }

  .setup-nav .q-btn:not(.csf-btn-ghost) {
    order: 1;
  }
}
</style>

<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">启用媒体服务器</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.enable" />
      </div>
    </div>

    <template v-if="form.enable">
      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">服务类型</div>
        </div>
        <div class="csf-field-row__control">
          <q-select v-model="form.kind" :options="kindOptions" standout dense emit-value map-options />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">{{ kindName }} 内网地址</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.address_url"
            standout
            dense
            :rules="[
              (val) => (form.enable && !!val) || '不能为空',
              (val) => val.match(/^https?:\/\/\w+(\.\w+)*(:[0-9]+)?\/?(\/[.\w]*)*$/) || '请输入正确的 URL',
            ]"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">API key</div>
          <div v-if="isJellyfin" class="csf-field-row__hint">在 Jellyfin 控制台 → API 密钥中创建</div>
        </div>
        <div class="csf-field-row__control">
          <q-input v-model="form.api_key" standout dense :rules="[(val) => (form.enable && !!val) || '不能为空']" />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">连接测试</div>
          <div class="csf-field-row__hint">验证地址与 API key 是否可用</div>
        </div>
        <div class="csf-field-row__control csf-field-row__control--inline">
          <btn-check-media-server />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">单次最多拉取条目数</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model.number="form.max_request_video_number"
            standout
            dense
            :rules="[(val) => (form.enable && !!val) || '不能为空', (val) => /^\d+$/.test(val) || '必须是整数']"
          />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';
import BtnCheckMediaServer from 'pages/settings/BtnCheckMediaServer';

const { media_server_settings: form } = toRefs(formModel);

const kindOptions = [
  { label: 'Emby', value: 'emby' },
  { label: 'Jellyfin', value: 'jellyfin' },
];

const isJellyfin = computed(() => formModel.media_server_settings?.kind === 'jellyfin');
const kindName = computed(() => (isJellyfin.value ? 'Jellyfin' : 'Emby'));
</script>

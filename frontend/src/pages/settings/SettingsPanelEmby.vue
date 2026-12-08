<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">启用 Emby</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.enable" />
      </div>
    </div>

    <template v-if="form.enable">
      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">Emby 内网地址</div>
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
          <btn-check-emby-server />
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

      <div class="csf-field-row csf-field-row--toggle">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">是否跳过已观看的</div>
        </div>
        <div class="csf-field-row__control csf-field-row__control--inline">
          <q-toggle v-model="form.skip_watched" />
        </div>
      </div>

      <div class="csf-field-row csf-field-row--toggle">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">自动匹配 IMDB ID</div>
          <div class="csf-field-row__hint">开启后由程序自动匹配，无需手动指定</div>
        </div>
        <div class="csf-field-row__control csf-field-row__control--inline">
          <q-toggle v-model="form.auto_or_manual" :disable="form.auto_or_manual" />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';
import BtnCheckEmbyServer from 'pages/settings/BtnCheckEmbyServer';

const { emby_settings: form } = toRefs(formModel);
</script>

<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">接口异常通知</div>
        <div class="csf-field-row__hint">仅维护者使用，普通部署无需配置。</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.enable" />
      </div>
    </div>

    <div v-if="form.enable" class="csf-field-row">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">Bark 服务地址</div>
      </div>
      <div class="csf-field-row__control">
        <q-input v-model="form.bark_server_address" standout dense />
      </div>
    </div>
  </div>
</template>

<script setup>
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';

const { developer_settings: form } = toRefs(formModel);
</script>

<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">API key</div>
        <div class="csf-field-row__hint">
          本程序提供了一组面向开发者的接口，通过 API key 鉴权。接口说明见
          <a :href="apiKeyDocUrl" class="text-primary" target="_blank">开发文档</a>。
        </div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.api_key_settings.enabled" />
      </div>
    </div>

    <template v-if="form.api_key_settings.enabled">
      <div class="csf-field-row csf-field-row--action">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">访问密钥</div>
          <div class="csf-field-row__hint">重新生成后旧密钥立即失效。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input v-model="form.api_key_settings.key" standout dense :rules="[(val) => !!val || '不能为空']" readonly>
            <template #append>
              <copy-to-clipboard-btn v-if="form.api_key_settings.key" :text="form.api_key_settings.key" size="sm" />
            </template>
          </q-input>
        </div>
        <div class="csf-field-row__action">
          <q-btn class="csf-btn-soft" label="重新生成密钥" color="primary" @click="generateApiKey" />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { toRefs } from '@vueuse/core';
import CopyToClipboardBtn from 'components/CopyToClipboardBtn';
import { formModel } from 'pages/settings/use-settings';

const { experimental_function: form } = toRefs(formModel);

const apiKeyDocUrl = [
  'https://github.com/ChineseSubFinder/ChineseSubFinder/blob/docs/DesignFile/',
  'ApiKey%E8%AE%BE%E8%AE%A1/ApiKey%E8%AE%BE%E8%AE%A1.md',
].join('');

const generateUuid = () =>
  'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    // eslint-disable-next-line no-bitwise
    const r = (Math.random() * 16) | 0;
    // eslint-disable-next-line no-bitwise
    const v = c === 'x' ? (r & 0x3) | 0x8 : r;
    return v.toString(16);
  });

const generateApiKey = () => {
  formModel.experimental_function.api_key_settings.key = generateUuid();
};
</script>

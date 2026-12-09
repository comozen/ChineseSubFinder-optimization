<template>
  <div class="csf-field-group">
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">启用 AI</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.enable" />
      </div>
    </div>

    <template v-if="form.enable">
      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">服务商</div>
          <div class="csf-field-row__hint">选择预设会自动填入接口地址，之后仍可手动修改。</div>
        </div>
        <div class="csf-field-row__control">
          <q-select
            v-model="form.provider"
            :options="providerOptions"
            standout
            dense
            emit-value
            map-options
            @update:model-value="onProviderChange"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">接口地址</div>
          <div class="csf-field-row__hint">需要填到 /v1 这一层。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.base_url"
            standout
            dense
            placeholder="https://api.openai.com/v1"
            :rules="[(val) => (form.enable && !!val) || '不能为空']"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">API key</div>
          <div class="csf-field-row__hint">Ollama 本地部署可以留空。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input v-model="form.api_key" standout dense />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">模型</div>
          <div class="csf-field-row__hint">填服务商提供的模型名。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.model"
            standout
            dense
            :placeholder="modelPlaceholder"
            :rules="[(val) => (form.enable && !!val) || '不能为空']"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">连接测试</div>
          <div class="csf-field-row__hint">验证接口地址与 API key 是否可用</div>
        </div>
        <div class="csf-field-row__control csf-field-row__control--inline">
          <btn-check-ai />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { toRefs } from '@vueuse/core';
import { formModel } from 'pages/settings/use-settings';
import BtnCheckAi from 'pages/settings/BtnCheckAi';
import {
  AI_PROVIDER_NAME_MAP,
  AI_PROVIDER_BASE_URL_MAP,
  AI_PROVIDER_MODEL_PLACEHOLDER_MAP,
} from 'src/constants/SettingConstants';

const { ai_settings: form } = toRefs(formModel);

const providerOptions = Object.keys(AI_PROVIDER_NAME_MAP).map((k) => ({
  label: AI_PROVIDER_NAME_MAP[k],
  value: k,
}));

const modelPlaceholder = computed(() => AI_PROVIDER_MODEL_PLACEHOLDER_MAP[form.value.provider] ?? '');

const onProviderChange = (provider) => {
  form.value.base_url = AI_PROVIDER_BASE_URL_MAP[provider] ?? '';
};
</script>

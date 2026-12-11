<template>
  <q-btn class="csf-btn-soft" label="检测 AI 服务" color="primary" :loading="loading" @click="check" />
</template>

<script setup>
import { ref } from 'vue';
import CommonApi from 'src/api/CommonApi';
import { SystemMessage } from 'src/utils/message';
import { formModel } from 'pages/settings/use-settings';

const loading = ref(false);

const check = async () => {
  loading.value = true;
  const [res, err] = await CommonApi.checkAiSettings({
    provider: formModel.ai_settings.provider,
    base_url: formModel.ai_settings.base_url,
    api_key: formModel.ai_settings.api_key,
    proxy_settings: formModel.advanced_settings.proxy_settings,
  });
  if (err !== null) {
    SystemMessage.error(err.message);
  } else if (res.message !== 'true') {
    SystemMessage.error(`AI 服务连接异常：${res.message}`);
  } else {
    SystemMessage.success('AI 服务连接正常');
  }
  loading.value = false;
};
</script>

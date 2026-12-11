<template>
  <q-btn class="csf-btn-soft" label="检测服务" color="primary" :loading="loading" @click="checkServer" />
</template>

<script setup>
import { ref } from 'vue';
import CommonApi from 'src/api/CommonApi';
import { SystemMessage } from 'src/utils/message';
import { formModel } from 'pages/settings/use-settings';

const loading = ref(false);

const checkServer = async () => {
  loading.value = true;
  const [res, err] = await CommonApi.checkMediaServer({
    kind: formModel.media_server_settings.kind,
    address_url: formModel.media_server_settings.address_url,
    api_key: formModel.media_server_settings.api_key,
  });
  if (err !== null) {
    SystemMessage.error(err.message);
  } else if (res.message !== 'ok') {
    SystemMessage.error(res.message);
  } else {
    SystemMessage.success('媒体服务器连接正常');
  }
  loading.value = false;
};
</script>

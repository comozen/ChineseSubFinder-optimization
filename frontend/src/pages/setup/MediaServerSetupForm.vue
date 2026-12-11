<template>
  <q-form ref="form">
    <q-list dense>
      <q-item>
        <q-item-section>
          <q-item-label>{{ kindName }}的内网URL</q-item-label>
        </q-item-section>
        <q-item-section>
          <q-input
            v-model="setupState.form.mediaServerConfig.url"
            standout
            dense
            :rules="[
              (val) => !!val || '不能为空',
              (val) => val.match(/^https?:\/\/\w+(\.\w+)*(:[0-9]+)?\/?(\/[.\w]*)*$/) || '请输入正确的URL',
            ]"
          />
        </q-item-section>
      </q-item>
      <q-item>
        <q-item-section>
          <q-item-label>APIKey</q-item-label>
          <q-item-label v-if="isJellyfin" caption>在 Jellyfin 控制台 → API 密钥中创建</q-item-label>
        </q-item-section>
        <q-item-section>
          <q-input
            v-model="setupState.form.mediaServerConfig.apiKey"
            standout
            dense
            :rules="[(val) => !!val || '不能为空']"
          />
        </q-item-section>
      </q-item>
      <q-item>
        <q-item-section>
          <q-item-label>获取最多的剧集数量</q-item-label>
        </q-item-section>
        <q-item-section>
          <q-input
            v-model.number="setupState.form.mediaServerConfig.limitCount"
            standout
            dense
            :rules="[(val) => !!val || '不能为空', (val) => /^\d+$/.test(val) || '必须是整数']"
          />
        </q-item-section>
      </q-item>
    </q-list>
  </q-form>
</template>

<script setup>
import { computed } from 'vue';
import { setupState } from 'pages/setup/use-setup';

const isJellyfin = computed(() => setupState.form.mediaServer === 'jellyfin');
const kindName = computed(() => (isJellyfin.value ? 'Jellyfin' : 'Emby'));
</script>

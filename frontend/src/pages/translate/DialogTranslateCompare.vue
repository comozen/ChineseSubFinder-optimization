<template>
  <q-dialog v-model="model">
    <q-card class="compare-dialog">
      <q-card-section class="compare-dialog__header">
        <div class="compare-dialog__heading">
          <div class="compare-dialog__title" :title="data?.video_name">{{ data?.video_name }}</div>
          <div class="compare-dialog__hint">{{ hint }}</div>
        </div>
        <q-btn icon="close" flat round dense v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="compare-dialog__body">
        <div v-if="loading" class="compare-dialog__state">{{ loadingText }}</div>
        <div v-else-if="error" class="compare-dialog__state text-negative">{{ error }}</div>
        <div v-else-if="cues.length === 0" class="compare-dialog__state">没有可对照的字幕</div>

        <q-virtual-scroll v-else :items="cues" separator class="compare-dialog__list">
          <template #default="{ item }">
            <q-item dense class="compare-dialog__row">
              <q-item-section side class="compare-dialog__time">{{ item.start }}</q-item-section>

              <q-item-section class="compare-dialog__source">{{ item.source }}</q-item-section>

              <q-item-section class="compare-dialog__target">{{ item.target }}</q-item-section>
            </q-item>
          </template>
        </q-virtual-scroll>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { langName } from 'src/utils/language';

const props = defineProps({
  modelValue: Boolean,
  recordId: Number,
});

const emit = defineEmits(['update:modelValue']);

const model = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const POLL_INTERVAL = 3000;
const MAX_POLL = 120;

const loading = ref(false);
const loadingText = ref('正在加载…');
const error = ref('');
const data = ref(null);

const cues = computed(() => data.value?.cues ?? []);

const hint = computed(() => {
  if (data.value === null) {
    return '';
  }
  return `${langName(data.value.source_lang)} → ${langName(data.value.target_lang)} · 共 ${cues.value.length} 条`;
});

const sleep = (ms) =>
  new Promise((resolve) => {
    setTimeout(resolve, ms);
  });

// 旧记录没有源字幕缓存，后端要先把字幕轨从视频里导出来，这一步可能长达几分钟
const fetchCompare = async (id) => {
  const [res, err] = await LibraryApi.getTranslateRecordCompare({ id });

  if (err !== null) {
    error.value = `加载失败：${err.message}`;
    return true;
  }
  if (res.status === 'preparing') {
    loadingText.value = '正在从视频里导出源字幕，首次查看需要等一会儿…';
    return false;
  }

  data.value = res;
  return true;
};

const pollCompare = async (id, attempt = 0) => {
  const finished = await fetchCompare(id);
  if (finished || attempt >= MAX_POLL) {
    return;
  }
  await sleep(POLL_INTERVAL);
  await pollCompare(id, attempt + 1);
};

watch(
  () => [props.modelValue, props.recordId],
  async ([visible, id]) => {
    if (visible !== true || !id) {
      return;
    }

    loading.value = true;
    loadingText.value = '正在加载…';
    error.value = '';
    data.value = null;

    await pollCompare(id);

    loading.value = false;

    if (data.value === null && error.value === '') {
      error.value = '源字幕导出超时，请稍后重试';
    }
  },
  { immediate: true }
);
</script>

<style scoped lang="scss">
/* Quasar 给非全屏弹层加了 max-width: 560px（.q-dialog__inner--minimized > div），
   选择器带上 .q-dialog__inner 才压得过它 */
.q-dialog__inner .compare-dialog {
  display: flex;
  flex-direction: column;
  width: min(96vw, 1000px);
  max-width: min(96vw, 1000px);
  max-height: 92vh;
}

.compare-dialog__header {
  display: flex;
  align-items: flex-start;
  gap: var(--csf-space-3);
  padding: var(--csf-space-4) var(--csf-space-5);
}

.compare-dialog__heading {
  flex: 1 1 auto;
  min-width: 0;
}

.compare-dialog__title {
  overflow: hidden;
  font-size: 16px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.compare-dialog__hint {
  margin-top: var(--csf-space-1);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
}

/* 头部固定，只有对照列表滚动 */
.compare-dialog__body {
  flex: 1 1 auto;
  min-height: 0;
  height: min(70vh, 640px);
  padding: 0;
}

.compare-dialog__list {
  height: 100%;
}

.compare-dialog__state {
  padding: var(--csf-space-5);
  font-size: 13px;
  color: var(--csf-text-muted);
  text-align: center;
}

.compare-dialog__row {
  align-items: flex-start;
  padding: var(--csf-space-2) var(--csf-space-4);
}

.compare-dialog__time {
  width: 110px;
  padding-top: 2px;
  font-size: 12px;
  color: var(--csf-text-subtle);
  white-space: nowrap;
}

.compare-dialog__source {
  font-size: 13px;
  line-height: 1.6;
  color: var(--csf-text-secondary);
  white-space: pre-wrap;
  word-break: break-word;
}

.compare-dialog__target {
  font-size: 13px;
  line-height: 1.6;
  color: var(--csf-text);
  white-space: pre-wrap;
  word-break: break-word;
}
</style>

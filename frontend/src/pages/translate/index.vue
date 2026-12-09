<template>
  <q-page class="page-shell translate-records">
    <div class="page-toolbar">
      <div class="page-toolbar__group">
        <q-btn label="刷新" color="primary" icon="refresh" :loading="loading" @click="load">
          <template #loading>
            <q-spinner-hourglass class="on-left" />
            刷新中...
          </template>
        </q-btn>
      </div>

      <div class="page-toolbar__spacer"></div>

      <q-input v-model="keyword" outlined dense label="搜索电影名" class="translate-records__search">
        <template #append>
          <q-icon name="search" />
        </template>
      </q-input>
    </div>

    <div v-if="loading === false && records.length === 0" class="translate-records__empty">
      还没有翻译记录。在媒体库的内置字幕列表里点翻译图标即可生成。
    </div>

    <q-list v-else separator class="translate-records__list app-surface">
      <q-item v-for="record in filteredRecords" :key="record.id" class="translate-records__item">
        <q-item-section avatar class="translate-records__poster-wrap">
          <q-img
            v-if="record.poster_url"
            :src="getUrl(record.poster_url)"
            class="translate-records__poster"
            no-spinner
            fit="cover"
          />
          <div v-else class="translate-records__poster translate-records__poster--empty">
            <q-icon name="movie" size="18px" />
          </div>
        </q-item-section>

        <q-item-section>
          <div class="translate-records__name" :title="record.video_name">{{ record.video_name }}</div>

          <div class="translate-records__meta">
            <span>{{ langName(record.source_lang) }} → {{ langName(record.target_lang) }}</span>
            <span>{{ record.cue_count }} 条</span>
            <span>{{ record.model }}</span>
            <span>{{ formatTime(record.created_at) }}</span>
          </div>

          <div v-if="record.status === 'failed' && record.error_message" class="translate-records__error">
            {{ record.error_message }}
          </div>
        </q-item-section>

        <q-item-section side class="translate-records__side">
          <div class="translate-records__side-row">
            <div v-if="record.status === 'running' || record.status === 'pending'" class="translate-records__progress">
              <q-linear-progress :value="progressOf(record)" size="6px" rounded color="primary" />
              <span class="translate-records__progress-text">{{ progressText(record) }}</span>
            </div>

            <div
              v-else-if="record.status === 'failed'"
              class="translate-records__status translate-records__status--failed"
            >
              <q-icon name="error_outline" size="16px" />
              <span>失败</span>
            </div>

            <q-btn v-else icon="compare" label="中英对照" flat dense color="primary" @click="openCompare(record.id)" />

            <q-btn
              icon="delete_outline"
              flat
              dense
              round
              color="negative"
              title="删除这条记录"
              @click="confirmDelete(record)"
            />
          </div>
        </q-item-section>
      </q-item>
    </q-list>

    <dialog-translate-compare v-model="showCompare" :record-id="compareId" />
  </q-page>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { langName } from 'src/utils/language';
import { getUrl } from 'pages/library/use-library';
import DialogTranslateCompare from 'pages/translate/DialogTranslateCompare';

const $q = useQuasar();

const POLL_INTERVAL = 3000;

const records = ref([]);
const loading = ref(false);
const keyword = ref('');

const showCompare = ref(false);
const compareId = ref(0);

let pollTimer = null;

const filteredRecords = computed(() => {
  if (keyword.value === '') {
    return records.value;
  }
  const lower = keyword.value.toLowerCase();
  return records.value.filter((record) => record.video_name.toLowerCase().includes(lower));
});

const progressOf = (record) => {
  if (!record.total_cues) {
    return 0;
  }
  return record.done_cues / record.total_cues;
};

const progressText = (record) => {
  if (record.stage === 'exporting') {
    return '正在导出字幕轨…';
  }
  if (record.stage === 'writing') {
    return '正在写入字幕文件…';
  }
  if (record.stage === 'translating' && record.batch_size > 0) {
    const totalBatches = Math.ceil(record.total_cues / record.batch_size);
    const doneBatches = Math.ceil(record.done_cues / record.batch_size);
    return `翻译中 第 ${doneBatches}/${totalBatches} 批 · ${record.done_cues}/${record.total_cues} 条`;
  }
  return '准备中…';
};

const stopPolling = () => {
  if (pollTimer !== null) {
    clearInterval(pollTimer);
    pollTimer = null;
  }
};

async function load() {
  loading.value = true;
  const [res, err] = await LibraryApi.getTranslateRecords();
  loading.value = false;

  if (err !== null) {
    SystemMessage.error(err.message);
    stopPolling();
    return;
  }

  records.value = res ?? [];

  const hasActive = records.value.some((record) => record.status === 'running' || record.status === 'pending');
  if (hasActive && pollTimer === null) {
    pollTimer = setInterval(load, POLL_INTERVAL);
  } else if (hasActive === false) {
    stopPolling();
  }
}

const openCompare = (id) => {
  compareId.value = id;
  showCompare.value = true;
};

const confirmDelete = (record) => {
  $q.dialog({
    title: '删除翻译记录',
    message: `确定删除「${record.video_name}」的翻译记录吗？译文文件会保留在原位置。`,
    cancel: true,
    persistent: true,
  }).onOk(async () => {
    const [, err] = await LibraryApi.deleteTranslateRecord(record.id);
    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }
    SystemMessage.success('记录已删除');
    load();
  });
};

const formatTime = (value) => {
  if (!value) {
    return '-';
  }
  return new Date(value).toLocaleString('zh-CN', { hour12: false });
};

onMounted(load);
onBeforeUnmount(stopPolling);
</script>

<style scoped lang="scss">
.translate-records__search {
  width: min(100%, 300px);
}

.translate-records__empty {
  margin-top: var(--csf-space-4);
  font-size: 13px;
  color: var(--csf-text-muted);
}

.translate-records__list {
  margin-top: var(--csf-space-3);
  border-radius: var(--csf-radius-md);
}

.translate-records__item {
  padding: var(--csf-space-3) var(--csf-space-4);
}

.translate-records__poster-wrap {
  min-width: 44px;
  padding-right: var(--csf-space-3);
}

.translate-records__poster {
  width: 44px;
  height: 64px;
  border-radius: var(--csf-radius-xs);
  background: var(--csf-bg-muted);
}

.translate-records__poster--empty {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--csf-text-subtle);
}

.translate-records__name {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--csf-text);
  word-break: break-all;
}

.translate-records__meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--csf-space-1) var(--csf-space-3);
  margin-top: var(--csf-space-1);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
}

.translate-records__error {
  margin-top: var(--csf-space-2);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-negative);
  word-break: break-all;
}

.translate-records__side {
  min-width: 230px;
}

.translate-records__side-row {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--csf-space-2);
}

.translate-records__progress {
  display: grid;
  gap: var(--csf-space-1);
  width: 150px;
}

.translate-records__progress-text {
  font-size: 12px;
  color: var(--csf-text-muted);
  text-align: right;
}

.translate-records__status {
  display: inline-flex;
  align-items: center;
  gap: var(--csf-space-1);
  font-size: 12px;
  font-weight: 600;
}

.translate-records__status--failed {
  color: var(--csf-negative);
}
</style>

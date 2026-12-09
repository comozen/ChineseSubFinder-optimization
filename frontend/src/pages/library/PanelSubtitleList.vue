<template>
  <q-dialog v-model="model">
    <q-card class="sub-list-dialog">
      <q-card-section class="sub-list-dialog__header">
        <div class="sub-list-dialog__heading">
          <div class="sub-list-dialog__title">字幕列表</div>
          <div class="sub-list-dialog__hint">{{ hint }}</div>
        </div>
        <q-btn icon="close" flat round dense v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="sub-list-dialog__body">
        <div v-if="groups.length === 0" class="sub-list-dialog__empty">这个视频没有字幕</div>

        <q-list v-else dense class="sub-list">
          <template v-for="group in groups" :key="group.key">
            <q-item-label header class="sub-list__group">{{ group.label }}</q-item-label>

            <q-item
              v-for="item in group.items"
              :key="item.key"
              clickable
              v-ripple
              class="sub-list__item"
              :class="{ 'sub-list__item--embedded': item.embedded }"
              :title="item.title ?? '点击预览字幕内容'"
              @click="item.embedded ? emit('preview-embedded', item.sub) : emit('preview', item.url)"
            >
              <q-item-section side class="sub-list__index">{{ item.label }}</q-item-section>

              <q-item-section class="sub-list__name" :title="item.name">{{ item.name }}</q-item-section>

              <q-item-section v-if="item.embedded" side>
                <div class="sub-list__actions">
                  <q-btn
                    icon="translate"
                    flat
                    dense
                    round
                    size="sm"
                    title="用 AI 翻译这条字幕，存成同目录下的外挂字幕"
                    :loading="translatingKey === item.key"
                    :disable="translatingKey !== ''"
                    @click.stop="confirmTranslate(item)"
                  />
                </div>
              </q-item-section>

              <q-item-section v-else side>
                <div class="sub-list__actions">
                  <q-btn
                    :icon="fixState(item).icon"
                    :color="fixState(item).color"
                    :disable="fixState(item).status === 'pending'"
                    flat
                    dense
                    round
                    size="sm"
                    :title="fixState(item).title"
                    @click.stop="fixTimeline(item)"
                  />
                  <q-btn
                    icon="open_in_new"
                    flat
                    dense
                    round
                    size="sm"
                    title="打开原文件"
                    :href="getUrl(item.url)"
                    target="_blank"
                    rel="noopener noreferrer"
                    @click.stop
                  />
                  <q-btn
                    icon="delete_outline"
                    color="negative"
                    flat
                    dense
                    round
                    size="sm"
                    title="删除这个字幕文件"
                    @click.stop="confirmDelete(item)"
                  />
                </div>
              </q-item-section>
            </q-item>
          </template>
        </q-list>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, ref } from 'vue';
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { doFixSubtitleTimeline, getTimelineFixJobStatus, getUrl } from 'pages/library/use-library';
import { groupSubtitles, embeddedSubName, embeddedSubTitle } from 'src/utils/subtitle';

const props = defineProps({
  modelValue: Boolean,
  videoPath: String,
  videoName: String,
  subUrlList: {
    type: Array,
    default: () => [],
  },
  subFPathList: {
    type: Array,
    default: () => [],
  },
  embeddedSubs: {
    type: Array,
    default: () => [],
  },
});

const emit = defineEmits(['update:modelValue', 'preview', 'preview-embedded', 'changed']);

const $q = useQuasar();

const model = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const groups = computed(() => {
  const externalGroups = groupSubtitles(props.subUrlList).map((group) => ({
    ...group,
    label: `${group.label} · ${group.items.length}`,
    items: group.items.map((item) => ({
      ...item,
      key: item.url,
      label: `${item.index + 1}.`,
      fpath: props.subFPathList[item.index] ?? '',
    })),
  }));

  if (props.embeddedSubs.length === 0) {
    return externalGroups;
  }

  return [
    {
      key: 'embedded',
      label: `内置字幕 · ${props.embeddedSubs.length}`,
      items: props.embeddedSubs.map((sub) => ({
        key: `embedded-${sub.index}`,
        label: `#${sub.index}`,
        name: embeddedSubName(sub),
        title: `${embeddedSubTitle(sub)}，点击预览内容`,
        embedded: true,
        sub,
      })),
    },
    ...externalGroups,
  ];
});

const hint = computed(() => {
  const parts = [];
  if (props.videoName) {
    parts.push(props.videoName);
  }
  if (props.embeddedSubs.length > 0) {
    parts.push(`内置 ${props.embeddedSubs.length} 条`);
  }
  if (props.subUrlList.length > 0) {
    parts.push(`外挂 ${props.subUrlList.length} 条`);
  }
  return parts.join(' · ');
});

const fixState = (item) => {
  const status = getTimelineFixJobStatus({ videoPath: props.videoPath, subPath: item.fpath });
  switch (status) {
    case 'pending':
      return { status, icon: 'schedule', color: 'warning', title: '时间轴校准排队中' };
    case 'done':
      return { status, icon: 'check_circle', color: 'positive', title: '时间轴校准完成，点击可重新校准' };
    case 'failed':
    case 'timeout':
      return { status, icon: 'error', color: 'negative', title: '时间轴校准失败，点击可重试' };
    default:
      return { status, icon: 'av_timer', color: 'primary', title: '校时间轴' };
  }
};

const fixTimeline = (item) => {
  doFixSubtitleTimeline({ videoPath: props.videoPath, subPath: item.fpath });
};

const translatingKey = ref('');

const confirmTranslate = (item) => {
  $q.dialog({
    title: 'AI 翻译',
    message: '把这条内置字幕翻译成中文，存成视频同目录下的外挂字幕。',
    cancel: true,
    persistent: true,
  }).onOk(async () => {
    translatingKey.value = item.key;

    const [, err] = await LibraryApi.translateEmbeddedSub({
      video_f_path: props.videoPath,
      stream_index: item.sub.index,
    });

    translatingKey.value = '';

    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }

    SystemMessage.success('翻译已开始，可在翻译记录页查看进度');
    emit('changed');
  });
};

const confirmDelete = (item) => {
  $q.dialog({
    title: '删除字幕文件',
    message: `确定删除「${item.name}」吗？会直接删除本地文件，不可恢复。`,
    cancel: true,
    persistent: true,
  }).onOk(async () => {
    const [, err] = await LibraryApi.deleteSubtitle({
      video_f_path: props.videoPath,
      sub_f_path: item.fpath,
    });
    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }
    SystemMessage.success('字幕文件已删除');
    emit('changed');
  });
};
</script>

<style scoped lang="scss">
/* Quasar 给非全屏弹层加了 max-width: 560px（.q-dialog__inner--minimized > div），
   选择器带上 .q-dialog__inner 才压得过它 */
.q-dialog__inner .sub-list-dialog {
  display: flex;
  flex-direction: column;
  width: min(96vw, 560px);
  max-width: min(96vw, 560px);
  max-height: 86vh;
}

.sub-list-dialog__header {
  display: flex;
  align-items: flex-start;
  gap: var(--csf-space-3);
  padding: var(--csf-space-4) var(--csf-space-5);
}

.sub-list-dialog__heading {
  flex: 1 1 auto;
  min-width: 0;
}

.sub-list-dialog__title {
  font-size: 16px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.sub-list-dialog__hint {
  margin-top: var(--csf-space-1);
  overflow: hidden;
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 头部固定，只有列表滚动 */
.sub-list-dialog__body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  padding: 0;
}

.sub-list-dialog__empty {
  padding: var(--csf-space-5);
  font-size: 13px;
  color: var(--csf-text-muted);
  text-align: center;
}

.sub-list__group {
  padding: 10px 16px 4px;
  font-size: 12px;
  font-weight: 600;
  color: var(--csf-text-subtle);
}

.sub-list__item {
  padding: 0 16px;
}

.sub-list__item--embedded {
  min-height: 34px;
}

.sub-list__index {
  min-width: 44px;
  font-size: 12px;
  color: var(--csf-text-subtle);
}

.sub-list__name {
  min-width: 0;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sub-list__actions {
  display: flex;
  align-items: center;
  gap: var(--csf-space-1);
}
</style>

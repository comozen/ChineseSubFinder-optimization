<template>
  <q-list dense class="sub-list">
    <template v-for="group in groups" :key="group.key">
      <q-item-label header class="sub-list__group">{{ group.label }}</q-item-label>

      <q-item
        v-for="item in group.items"
        :key="item.url"
        clickable
        v-ripple
        v-close-popup
        title="点击预览字幕内容"
        @click="emit('preview', item.url)"
      >
        <q-item-section side>{{ item.index + 1 }}.</q-item-section>

        <q-item-section class="sub-list__name" :title="item.name">{{ item.name }}</q-item-section>

        <q-item-section side>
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
</template>

<script setup>
import { computed } from 'vue';
import { useQuasar } from 'quasar';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { doFixSubtitleTimeline, getTimelineFixJobStatus, getUrl } from 'pages/library/use-library';
import { groupSubtitles } from 'src/utils/subtitle';

const props = defineProps({
  videoPath: String,
  subUrlList: {
    type: Array,
    default: () => [],
  },
  subFPathList: {
    type: Array,
    default: () => [],
  },
});

const emit = defineEmits(['preview', 'changed']);

const $q = useQuasar();

const groups = computed(() =>
  groupSubtitles(props.subUrlList).map((group) => ({
    ...group,
    items: group.items.map((item) => ({ ...item, fpath: props.subFPathList[item.index] ?? '' })),
  }))
);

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
/* 限宽，避免长文件名把弹层撑到整页宽 */
.sub-list {
  min-width: 320px;
  max-width: 520px;
}

.sub-list__group {
  padding: 6px 12px 2px;
  font-size: 12px;
  font-weight: 600;
  color: var(--csf-text-subtle);
}

.sub-list__name {
  min-width: 0;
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

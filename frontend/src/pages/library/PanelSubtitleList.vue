<template>
  <q-dialog v-model="model" position="left" class="csf-drawer-root">
    <q-card class="csf-drawer">
      <q-card-section class="csf-overlay__header">
        <q-btn
          v-if="backable"
          icon="arrow_back"
          flat
          round
          dense
          class="csf-icon-btn--md"
          title="返回剧集列表"
          @click="emit('back')"
        />
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">字幕列表</div>
          <div class="csf-overlay__hint">{{ hint }}</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="csf-drawer__body">
        <div v-if="groups.length === 0" class="csf-overlay__empty">这个视频没有字幕</div>

        <q-list v-else separator class="csf-drawer-list">
          <template v-for="group in groups" :key="group.key">
            <q-item-label header class="csf-drawer-group">
              <span class="csf-drawer-group__pill" :class="`csf-drawer-group__pill--${group.key}`">
                {{ group.label }}
              </span>
            </q-item-label>

            <q-item
              v-for="item in group.items"
              :key="item.key"
              clickable
              v-ripple
              class="csf-drawer-row"
              :title="item.title ?? '点击预览字幕内容'"
              @click="item.embedded ? emit('preview-embedded', item.sub) : emit('preview', item.url)"
            >
              <q-item-section side class="csf-drawer-row__index">{{ item.label }}</q-item-section>

              <q-item-section class="csf-drawer-row__main" :title="item.name">
                <span class="csf-drawer-row__title">{{ item.name }}</span>
              </q-item-section>

              <q-item-section v-if="item.embedded" side class="csf-drawer-row__ops">
                <q-btn
                  class="csf-btn-soft"
                  color="primary"
                  icon="auto_awesome"
                  label="翻译"
                  flat
                  dense
                  title="用 AI 翻译这条字幕，存成同目录下的外挂字幕"
                  :loading="translatingKey === item.key"
                  :disable="translatingKey !== ''"
                  @click.stop="confirmTranslate(item)"
                />
              </q-item-section>

              <q-item-section v-else side class="csf-drawer-row__ops">
                <div class="csf-drawer-row__actions">
                  <q-btn
                    :icon="fixState(item).icon"
                    :color="fixState(item).color"
                    :disable="fixState(item).status === 'pending'"
                    flat
                    dense
                    round
                    class="csf-icon-btn"
                    :title="fixState(item).title"
                    @click.stop="fixTimeline(item)"
                  />
                  <q-btn
                    icon="open_in_new"
                    flat
                    dense
                    round
                    class="csf-icon-btn"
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
                    class="csf-icon-btn"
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
import { doFixSubtitleTimeline, getTimelineFixStatus, getUrl } from 'pages/library/use-library';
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
  backable: Boolean,
});

const emit = defineEmits(['update:modelValue', 'preview', 'preview-embedded', 'changed', 'back']);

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
    ...externalGroups,
    {
      key: 'embedded',
      label: `内封字幕 · ${props.embeddedSubs.length}`,
      items: props.embeddedSubs.map((sub) => ({
        key: `embedded-${sub.index}`,
        label: `#${sub.index}`,
        name: embeddedSubName(sub),
        title: `${embeddedSubTitle(sub)}，点击预览内容`,
        embedded: true,
        sub,
      })),
    },
  ];
});

const hint = computed(() => {
  const parts = [];
  if (props.videoName) {
    parts.push(props.videoName);
  }
  if (props.embeddedSubs.length > 0) {
    parts.push(`内封 ${props.embeddedSubs.length} 条`);
  }
  if (props.subUrlList.length > 0) {
    parts.push(`外挂 ${props.subUrlList.length} 条`);
  }
  return parts.join(' · ');
});

const fixState = (item) => {
  const status = getTimelineFixStatus({ videoPath: props.videoPath, subPath: item.fpath });
  switch (status) {
    case 'pending':
      return { status, icon: 'schedule', color: 'warning', title: '时间轴校准排队中' };
    case 'done':
      return { status, icon: 'check_circle', color: 'positive', title: '时间轴校准完成，点击可重新校准' };
    case 'failed':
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
    message: '把这条内封字幕翻译成中文，存成视频同目录下的外挂字幕。',
    ok: { flat: true, class: 'csf-btn-soft' },
    cancel: { flat: true, class: 'csf-btn-ghost' },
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

    SystemMessage.success('翻译已开始，可在任务页查看进度');
    emit('changed');
  });
};

const confirmDelete = (item) => {
  $q.dialog({
    title: '删除字幕文件',
    message: `确定删除「${item.name}」吗？会直接删除本地文件，不可恢复。`,
    ok: { flat: true, class: 'csf-btn-soft' },
    cancel: { flat: true, class: 'csf-btn-ghost' },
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

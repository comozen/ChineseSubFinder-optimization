<template>
  <span @click.stop="visible = true">
    <slot></slot>
  </span>

  <q-dialog v-model="visible">
    <q-card class="tv-detail">
      <q-card-section class="tv-detail__header">
        <div class="tv-detail__heading">
          <div class="tv-detail__title">{{ data.name }}</div>
          <div class="tv-detail__hint">共 {{ totalEpisodeCount }} 集</div>
        </div>
        <q-btn icon="close" flat round dense v-close-popup title="关闭" />
      </q-card-section>

      <q-tabs
        v-model="tab"
        dense
        active-color="primary"
        indicator-color="primary"
        align="justify"
        narrow-indicator
        class="tv-detail__tabs"
      >
        <q-tab v-for="item in categoryVideos" :key="item.season" :name="item.season" :label="`第 ${item.season} 季`" />
      </q-tabs>

      <q-separator />

      <div class="tv-detail__toolbar">
        <q-space />

        <btn-upload-multiple-for-tv :items="currentTabEpisodes" />
      </div>

      <q-separator />

      <q-tab-panels v-model="tab" animated class="tv-detail__panels">
        <q-tab-panel
          v-for="{ season, episodes } in categoryVideos"
          :key="season"
          :name="season"
          class="tv-detail__panel"
        >
          <q-list dense separator>
            <q-item v-for="item in episodes" :key="item.video_f_path" class="tv-detail__row">
              <q-item-section>
                <div class="tv-detail__episode">第 {{ padStart2(item.episode) }} 集</div>
              </q-item-section>

              <q-item-section side>
                <div class="tv-detail__actions">
                  <div
                    v-if="item.embedded_subs?.length"
                    class="tv-detail__embedded"
                    :title="item.embedded_subs.map(embeddedSubTitle).join('\n')"
                  >
                    <q-icon name="closed_caption" size="13px" />
                    <span class="tv-detail__embedded-text">内置 {{ embeddedLangSummary(item.embedded_subs) }}</span>
                  </div>

                  <btn-dialog-preview-video
                    v-if="hasNonDanmakuSub(item.sub_f_path_list)"
                    :subtitle-url-list="item.sub_url_list"
                    :video-url="item.video_url"
                    :path="item.video_f_path"
                  />

                  <btn-upload-subtitle :path="item.video_f_path" dense />

                  <q-btn
                    v-if="item.sub_f_path_list.length || item.embedded_subs?.length"
                    color="primary"
                    round
                    flat
                    dense
                    icon="closed_caption"
                    title="已有字幕（点开后可预览内容）"
                    @click.stop="openSubList(item)"
                  />
                  <q-btn v-else color="grey" round flat dense icon="closed_caption" @click.stop title="没有字幕" />

                  <btn-dialog-search-subtitle size="md" round :path="item.video_f_path" />
                </div>
              </q-item-section>
            </q-item>
          </q-list>
        </q-tab-panel>
      </q-tab-panels>
    </q-card>
  </q-dialog>

  <panel-subtitle-list
    v-model="showSubList"
    :video-path="subListTarget?.video_f_path ?? ''"
    :video-name="subListTarget?.name ?? ''"
    :sub-url-list="subListTarget?.sub_url_list ?? []"
    :sub-f-path-list="subListTarget?.sub_f_path_list ?? []"
    :embedded-subs="subListTarget?.embedded_subs ?? []"
    @preview="openSubtitlePreview"
    @preview-embedded="openEmbeddedPreview(subListTarget?.video_f_path ?? '', $event)"
    @changed="emit('changed')"
  />

  <dialog-subtitle-text v-model="showSubtitlePreview" :url="previewSubtitleUrl" />

  <dialog-subtitle-text v-model="showEmbeddedPreview" :content="embeddedPreviewContent" :name="embeddedPreviewName" />
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import BtnUploadSubtitle from 'pages/library/BtnUploadSubtitle';
import BtnDialogPreviewVideo from 'pages/library/BtnDialogPreviewVideo';
import BtnDialogSearchSubtitle from 'pages/library/BtnDialogSearchSubtitle';
import BtnUploadMultipleForTv from 'pages/library/tvs/BtnUploadMultipleForTv';
import { hasNonDanmakuSub, embeddedLangSummary, embeddedSubName, embeddedSubTitle } from 'src/utils/subtitle';
import PanelSubtitleList from 'pages/library/PanelSubtitleList';
import DialogSubtitleText from 'pages/library/DialogSubtitleText';

const props = defineProps({
  data: Object,
});

const emit = defineEmits(['changed']);

const visible = ref(false);
const tab = ref(null);

const showSubList = ref(false);
const subListTargetPath = ref('');

// 删除字幕后父组件会重建 one_video_info，按路径重新查找才能跟着刷新
const subListTarget = computed(
  () => props.data?.one_video_info?.find((e) => e.video_f_path === subListTargetPath.value) ?? null
);

const openSubList = (item) => {
  subListTargetPath.value = item.video_f_path;
  showSubList.value = true;
};

const showSubtitlePreview = ref(false);
const previewSubtitleUrl = ref('');

const showEmbeddedPreview = ref(false);
const embeddedPreviewContent = ref('');
const embeddedPreviewName = ref('');

const openSubtitlePreview = (url) => {
  previewSubtitleUrl.value = url;
  showSubtitlePreview.value = true;
};

const openEmbeddedPreview = async (videoFPath, sub) => {
  const [res, err] = await LibraryApi.getEmbeddedSubContent({
    video_f_path: videoFPath,
    stream_index: sub.index,
  });
  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }
  embeddedPreviewContent.value = res.content;
  embeddedPreviewName.value = embeddedSubName(sub);
  showEmbeddedPreview.value = true;
};

const categoryVideos = computed(() => {
  const result = [];
  props.data?.one_video_info?.forEach((item) => {
    const index = result.findIndex((entry) => entry.season === item.season);
    if (index === -1) {
      result.push({
        season: item.season,
        episodes: [item],
      });
      return;
    }
    result[index].episodes.push(item);
  });
  result.sort((a, b) => a.season - b.season);
  result.forEach((entry) => {
    entry.episodes.sort((a, b) => a.episode - b.episode);
  });
  return result;
});

watch(categoryVideos, () => {
  if (categoryVideos.value.length > 0 && tab.value === null) {
    tab.value = categoryVideos.value[0].season;
  }
});

const currentTabEpisodes = computed(
  () => categoryVideos.value.find((entry) => entry.season === tab.value)?.episodes ?? []
);

const totalEpisodeCount = computed(() => props.data?.one_video_info?.length ?? 0);

const padStart2 = (num) => {
  if (num < 10) {
    return `0${num}`;
  }
  return num;
};
</script>

<style scoped lang="scss">
/* Quasar 给非全屏弹层加了 max-width: 560px（.q-dialog__inner--minimized > div），
   选择器带上 .q-dialog__inner 才压得过它 */
.q-dialog__inner .tv-detail {
  display: flex;
  flex-direction: column;
  width: min(96vw, 900px);
  max-width: min(96vw, 900px);
  max-height: 92vh;
}

.tv-detail__header {
  display: flex;
  align-items: flex-start;
  gap: var(--csf-space-3);
  padding: var(--csf-space-4) var(--csf-space-5);
}

.tv-detail__heading {
  flex: 1 1 auto;
  min-width: 0;
}

.tv-detail__title {
  font-size: 16px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.tv-detail__hint {
  margin-top: var(--csf-space-1);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
}

.tv-detail__tabs :deep(.q-tab) {
  max-width: 150px;
}

.tv-detail__toolbar {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  padding: var(--csf-space-2) var(--csf-space-4);
}

/* 头部、季标签、批量工具栏固定，只有剧集列表滚动。
   选择器带上 .tv-detail 是为了压过 Quasar 的 .q-panel-parent / .q-tab-panel 默认值 */
.tv-detail .tv-detail__panels {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  background: transparent;
}

.tv-detail .tv-detail__panel {
  padding: 0;
}

.tv-detail__episode {
  font-size: 14px;
  color: var(--csf-text);
}

/* 行内操作：全部统一成同尺寸圆形图标，悬停反馈一致 */
.tv-detail__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: var(--csf-space-1);
}

/* 内置字幕标记：与圆形图标按钮同高，视觉上区分于可点击操作 */
.tv-detail__embedded {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 32px;
  max-width: 180px;
  padding: 0 10px;
  border-radius: 999px;
  background: var(--csf-bg-muted);
  color: var(--csf-info);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.tv-detail__embedded-text {
  overflow: hidden;
  text-overflow: ellipsis;
}

.tv-detail__actions :deep(.q-btn) {
  width: 32px;
  height: 32px;
  min-height: 32px;
  padding: 0;
  border-radius: 50%;
}

.tv-detail__actions :deep(.q-btn .q-icon) {
  font-size: 18px;
}
</style>

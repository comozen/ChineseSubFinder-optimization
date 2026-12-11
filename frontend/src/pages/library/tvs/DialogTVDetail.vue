<template>
  <!-- 触发区本身是入口：补 role / tabindex / 键盘事件，键盘用户才能打开剧集详情 -->
  <span
    role="button"
    tabindex="0"
    @click.stop="visible = true"
    @keydown.enter.prevent.stop="visible = true"
    @keydown.space.prevent.stop="visible = true"
  >
    <slot></slot>
  </span>

  <q-dialog v-model="visible" position="left" class="csf-drawer-root">
    <q-card class="csf-drawer">
      <q-card-section class="csf-overlay__header">
        <div class="csf-overlay__heading">
          <div class="csf-overlay__title">{{ data.name }}</div>
          <div class="csf-overlay__hint">共 {{ totalEpisodeCount }} 集</div>
        </div>
        <q-btn icon="close" flat round dense class="csf-icon-btn--md" v-close-popup title="关闭" />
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
          <q-list separator class="csf-drawer-list">
            <q-item v-for="item in episodes" :key="item.video_f_path" class="csf-drawer-row">
              <q-item-section class="csf-drawer-row__main">
                <div class="csf-drawer-row__title">
                  第 {{ padStart2(item.episode) }} 集
                  <span
                    v-if="item.embedded_subs?.length"
                    class="tv-detail__embedded"
                    :title="item.embedded_subs.map(embeddedSubTitle).join('\n')"
                  >
                    <q-icon name="closed_caption" size="13px" />
                    <span class="tv-detail__embedded-text">内封 {{ embeddedLangSummary(item.embedded_subs) }}</span>
                  </span>
                </div>
              </q-item-section>

              <q-item-section side class="csf-drawer-row__ops">
                <div class="csf-drawer-row__actions tv-detail__actions">
                  <btn-dialog-search-subtitle size="md" round :path="item.video_f_path" />

                  <btn-upload-subtitle :path="item.video_f_path" dense class="csf-icon-btn" />

                  <q-btn
                    v-if="item.sub_f_path_list.length || item.embedded_subs?.length"
                    color="primary"
                    round
                    flat
                    dense
                    class="csf-icon-btn"
                    icon="closed_caption"
                    title="已有字幕（点开后可预览内容）"
                    @click.stop="openSubList(item)"
                  />
                  <q-btn
                    v-else
                    class="csf-btn-muted csf-icon-btn"
                    round
                    flat
                    dense
                    icon="closed_caption"
                    @click.stop
                    title="没有字幕"
                  />

                  <btn-dialog-preview-video
                    :subtitle-url-list="item.sub_url_list"
                    :video-url="item.video_url"
                    :path="item.video_f_path"
                  />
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
    backable
    :video-path="subListTarget?.video_f_path ?? ''"
    :video-name="subListTarget?.name ?? ''"
    :sub-url-list="subListTarget?.sub_url_list ?? []"
    :sub-f-path-list="subListTarget?.sub_f_path_list ?? []"
    :embedded-subs="subListTarget?.embedded_subs ?? []"
    @back="showSubList = false"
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
import { embeddedLangSummary, embeddedSubName, embeddedSubTitle } from 'src/utils/subtitle';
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
/* 外壳与列表行的样式在 app.scss 的「抽屉浮层共享规范」里，这里只放剧集列表特有的部分 */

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
   选择器带上 .csf-drawer 是为了压过 Quasar 的 .q-panel-parent / .q-tab-panel 默认值 */
.csf-drawer .tv-detail__panels {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  overscroll-behavior: contain;
  background: transparent;
}

.csf-drawer .tv-detail__panel {
  padding: 0;
}

/* 一集的操作比字幕行多，窄屏允许换行并靠右 */
.tv-detail__actions {
  flex-wrap: wrap;
  justify-content: flex-end;
}

/* 剧集标题后面跟着胶囊，用 flex 让两者垂直居中并排 */
.csf-drawer .tv-detail__panel .csf-drawer-row__title {
  display: flex;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  -webkit-box-orient: unset;
  -webkit-line-clamp: unset;
}
</style>

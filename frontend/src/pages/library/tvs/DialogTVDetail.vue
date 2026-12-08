<template>
  <span @click.stop="visible = true">
    <slot></slot>
  </span>

  <q-dialog v-model="visible">
    <q-card class="tv-detail">
      <q-card-section class="tv-detail__header">
        <div class="tv-detail__heading">
          <div class="tv-detail__title">{{ data.name }}</div>
          <div class="tv-detail__hint">共 {{ totalEpisodeCount }} 集 · 勾选后可批量下载、锁定或解锁</div>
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
        <q-checkbox
          :model-value="selectAllValue"
          indeterminate-value="maybe"
          @click="handleSelectAll"
          title="全选 / 反选"
        />

        <q-btn color="primary" label="下载选中" flat :disable="selection.length === 0" @click="downloadSelection" />

        <q-btn
          color="primary"
          icon="lock"
          title="锁定选中视频"
          flat
          :disable="selection.length === 0"
          @click="skipAll(true)"
        />

        <q-btn
          color="primary"
          icon="lock_open"
          title="解锁选中视频"
          flat
          :disable="selection.length === 0"
          @click="skipAll(false)"
        />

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
              <q-item-section side>
                <q-checkbox v-model="selection" :val="item" />
              </q-item-section>

              <q-item-section>
                <div class="tv-detail__episode">第 {{ padStart2(item.episode) }} 集</div>
              </q-item-section>

              <q-item-section side>
                <div class="tv-detail__actions">
                  <btn-dialog-preview-video
                    v-if="hasNonDanmakuSub(item.sub_f_path_list)"
                    :subtitle-url-list="item.sub_url_list"
                    :video-url="item.video_url"
                    :path="item.video_f_path"
                  />

                  <q-btn
                    v-if="hasNonDanmakuSub(item.sub_f_path_list)"
                    color="primary"
                    round
                    flat
                    dense
                    icon="av_timer"
                    title="校时间轴"
                    @click.stop
                  >
                    <q-popup-proxy anchor="top right">
                      <q-list dense class="tv-detail__subtitle-list">
                        <q-item
                          v-for="(subUrl, index) in item.sub_url_list"
                          :key="`${subUrl}-fix`"
                          clickable
                          v-ripple
                          v-close-popup
                          @click="
                            doFixSubtitleTimeline({
                              videoPath: item.video_f_path,
                              subPath: item.sub_f_path_list[index],
                            })
                          "
                        >
                          <q-item-section side>{{ index + 1 }}.</q-item-section>
                          <q-item-section class="overflow-hidden ellipsis" :title="subUrl.split(/\/|\\/).pop()">
                            {{ subUrl.split(/\/|\\/).pop() }}
                          </q-item-section>
                          <q-item-section side>
                            <q-icon
                              v-if="timelineFixStatus(item.video_f_path, item.sub_f_path_list[index]) === 'pending'"
                              name="schedule"
                              color="warning"
                              size="18px"
                            />
                            <q-icon
                              v-else-if="timelineFixStatus(item.video_f_path, item.sub_f_path_list[index]) === 'done'"
                              name="check_circle"
                              color="positive"
                              size="18px"
                            />
                            <q-icon
                              v-else-if="
                                ['failed', 'timeout'].includes(
                                  timelineFixStatus(item.video_f_path, item.sub_f_path_list[index])
                                )
                              "
                              name="error"
                              color="negative"
                              size="18px"
                            />
                          </q-item-section>
                          <q-item-section side>
                            <q-icon name="av_timer" color="primary" size="18px" />
                          </q-item-section>
                        </q-item>
                      </q-list>
                    </q-popup-proxy>
                  </q-btn>

                  <btn-upload-subtitle :path="item.video_f_path" dense />

                  <btn-ignore-video :path="item.video_f_path" :video-type="VIDEO_TYPE_TV" />

                  <q-btn
                    v-if="item.sub_f_path_list.length"
                    color="primary"
                    round
                    flat
                    dense
                    icon="closed_caption"
                    @click.stop
                    title="已有字幕（点开后可预览内容）"
                  >
                    <q-popup-proxy anchor="top right">
                      <q-list dense class="tv-detail__subtitle-list">
                        <template v-for="group in groupSubtitles(item.sub_url_list)" :key="group.key">
                          <q-item-label header class="tv-detail__subtitle-group">{{ group.label }}</q-item-label>

                          <q-item
                            v-for="sub in group.items"
                            :key="sub.url"
                            clickable
                            v-ripple
                            v-close-popup
                            title="点击预览字幕内容"
                            @click="openSubtitlePreview(sub.url)"
                          >
                            <q-item-section side>{{ sub.index + 1 }}.</q-item-section>

                            <q-item-section class="overflow-hidden ellipsis" :title="sub.name">
                              {{ sub.name }}
                            </q-item-section>

                            <q-item-section side>
                              <q-btn
                                icon="open_in_new"
                                flat
                                dense
                                round
                                size="sm"
                                title="打开原文件"
                                :href="getUrl(sub.url)"
                                target="_blank"
                                rel="noopener noreferrer"
                                @click.stop
                              />
                            </q-item-section>
                          </q-item>
                        </template>
                      </q-list>
                    </q-popup-proxy>
                  </q-btn>
                  <q-btn v-else color="grey" round flat dense icon="closed_caption" @click.stop title="没有字幕" />

                  <btn-dialog-search-subtitle size="md" round :path="item.video_f_path" />

                  <q-btn
                    color="primary"
                    round
                    flat
                    dense
                    icon="download_for_offline"
                    title="加入下载队列"
                    @click="downloadSubtitle(item)"
                  />
                </div>
              </q-item-section>
            </q-item>
          </q-list>
        </q-tab-panel>
      </q-tab-panels>
    </q-card>
  </q-dialog>

  <dialog-subtitle-text v-model="showSubtitlePreview" :url="previewSubtitleUrl" />
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { VIDEO_TYPE_TV } from 'src/constants/SettingConstants';
import { useQuasar } from 'quasar';
import { useSelection } from 'src/composables/use-selection';
import BtnIgnoreVideo from 'pages/library/BtnIgnoreVideo';
import eventBus from 'vue3-eventbus';
import BtnUploadSubtitle from 'pages/library/BtnUploadSubtitle';
import BtnDialogPreviewVideo from 'pages/library/BtnDialogPreviewVideo';
import BtnDialogSearchSubtitle from 'pages/library/BtnDialogSearchSubtitle';
import BtnUploadMultipleForTv from 'pages/library/tvs/BtnUploadMultipleForTv';
import { doFixSubtitleTimeline, getTimelineFixJobStatus, getUrl } from 'pages/library/use-library';
import { groupSubtitles, hasNonDanmakuSub } from 'src/utils/subtitle';
import DialogSubtitleText from 'pages/library/DialogSubtitleText';

const props = defineProps({
  data: Object,
});

const $q = useQuasar();
const visible = ref(false);
const tab = ref(null);

const showSubtitlePreview = ref(false);
const previewSubtitleUrl = ref('');

const openSubtitlePreview = (url) => {
  previewSubtitleUrl.value = url;
  showSubtitlePreview.value = true;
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

const { selectAllValue, handleSelectAll, selection } = useSelection(currentTabEpisodes);

watch(tab, () => {
  selection.value = [];
});

const padStart2 = (num) => {
  if (num < 10) {
    return `0${num}`;
  }
  return num;
};

const downloadSubtitle = async (items) => {
  const downloadList = items instanceof Array ? items : [items];
  $q.dialog({
    title: `加入 ${downloadList.length} 个下载任务`,
    message: '选择下载任务类型',
    options: {
      model: 3,
      type: 'radio',
      items: [
        { label: '插队任务', value: 3 },
        { label: '一次性任务（成功后忽略）', value: 0 },
      ],
    },
    cancel: true,
    persistent: true,
  }).onOk(async (val) => {
    const promises = downloadList.map(async (item) => {
      const [, err] = await LibraryApi.downloadSubtitle({
        video_type: VIDEO_TYPE_TV,
        physical_video_file_full_path: item.video_f_path,
        task_priority_level: val,
        media_server_inside_video_id: item.media_server_inside_video_id,
      });
      if (err !== null) {
        return Promise.reject(err);
      }
      return Promise.resolve();
    });

    const result = await Promise.allSettled(promises);
    const successCount = result.filter((item) => item.status === 'fulfilled').length;
    const errorCount = result.filter((item) => item.status === 'rejected').length;
    const msg = `成功加入 ${successCount} 个任务到下载队列${errorCount ? `，失败 ${errorCount} 个` : ''}`;
    SystemMessage.success(msg);
  });
};

const skipAll = async (isSkip) => {
  $q.dialog({
    title: `${isSkip ? '锁定' : '解锁'}选中视频`,
    message: `确定要${isSkip ? '锁定' : '解锁'}选中视频吗？`,
    cancel: true,
    persistent: true,
  }).onOk(async () => {
    const [, err] = await LibraryApi.setSkipInfo({
      video_skip_infos: selection.value.map((item) => ({
        video_type: VIDEO_TYPE_TV,
        physical_video_file_full_path: item.video_f_path,
        is_bluray: false,
        is_skip: isSkip,
      })),
    });
    if (err !== null) {
      SystemMessage.error(err.message);
      return;
    }

    const [res, err2] = await LibraryApi.getSkipInfo({
      video_skip_infos: selection.value.map((item) => ({
        video_type: VIDEO_TYPE_TV,
        physical_video_file_full_path: item.video_f_path,
        is_bluray: false,
        is_skip: true,
      })),
    });
    if (err2 !== null) {
      SystemMessage.error(err2.message);
      return;
    }

    selection.value.forEach((item, index) => {
      eventBus.emit(`refresh-skip-status-${item.video_f_path}`, res.is_skips[index]);
    });

    SystemMessage.success('操作成功');
  });
};

const downloadSelection = () => {
  downloadSubtitle(selection.value);
};

const timelineFixStatus = (videoPath, subPath) =>
  getTimelineFixJobStatus({
    videoPath,
    subPath,
  });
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

.tv-detail__subtitle-list {
  min-width: 320px;
}

.tv-detail__subtitle-group {
  padding: 6px 12px 2px;
  font-size: 12px;
  font-weight: 600;
  color: var(--csf-text-subtle);
}
</style>

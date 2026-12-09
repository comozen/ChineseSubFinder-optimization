<template>
  <q-card flat class="tv-card">
    <div class="tv-card__cover">
      <div v-if="!posterInfo?.url" class="tv-card__cover-placeholder"></div>
      <q-img v-else :src="getUrl(posterInfo.url)" class="tv-card__image" no-spinner style="height: 240px" fit="cover" />

      <div v-if="embeddedVideoCount > 0" class="tv-card__embedded" :title="`${embeddedVideoCount} 集带内置字幕`">
        <q-icon name="closed_caption" size="13px" />
        <span class="tv-card__embedded-text">内置 {{ embeddedVideoCount }}/{{ totalVideoCount }}</span>
      </div>
    </div>

    <div class="tv-card__body">
      <div class="tv-card__title text-ellipsis-line-2" :title="data.name">{{ data.name }}</div>

      <div class="tv-card__footer">
        <div class="tv-card__detail-trigger" title="点击查看剧集与字幕">
          <dialog-t-v-detail :data="detailInfo" @changed="getDetailInfo">
            <div class="tv-card__count" :class="{ 'has-subtitle': hasSubtitleVideoCount > 0 }">
              <q-icon :name="hasSubtitleVideoCount > 0 ? 'subtitles' : 'subtitles_off'" size="16px" />
              <span class="tv-card__count-text">{{ hasSubtitleVideoCount }}/{{ totalVideoCount }}</span>
            </div>
          </dialog-t-v-detail>
        </div>

        <div class="tv-card__upload" @click.stop>
          <btn-upload-multiple-for-tv :items="detailInfo?.one_video_info ?? []" />
        </div>
      </div>
    </div>
  </q-card>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue';
import DialogTVDetail from 'pages/library/tvs/DialogTVDetail';
import BtnUploadMultipleForTv from 'pages/library/tvs/BtnUploadMultipleForTv';
import LibraryApi from 'src/api/LibraryApi';
import { getUrl, subtitleUploadList } from 'pages/library/use-library';
import { hasNonDanmakuSub } from 'src/utils/subtitle';

const props = defineProps({
  data: Object,
});

const posterInfo = ref(null);
const detailInfo = ref(null);

const getPosterInfo = async () => {
  const [res] = await LibraryApi.getTvPoster({
    name: props.data.name,
    main_root_dir_f_path: props.data.main_root_dir_f_path,
    root_dir_path: props.data.root_dir_path,
  });
  posterInfo.value = res;
};

const getDetailInfo = async () => {
  const [res] = await LibraryApi.getTvDetail({
    name: props.data.name,
    main_root_dir_f_path: props.data.main_root_dir_f_path,
    root_dir_path: props.data.root_dir_path,
  });
  detailInfo.value = res;
};

const hasSubtitleVideoCount = computed(
  () => detailInfo.value?.one_video_info.filter((e) => hasNonDanmakuSub(e.sub_f_path_list)).length
);

const totalVideoCount = computed(() => detailInfo.value?.one_video_info?.length ?? 0);

const embeddedVideoCount = computed(
  () => detailInfo.value?.one_video_info.filter((e) => (e.embedded_subs?.length ?? 0) > 0).length
);

watch(subtitleUploadList, (val, oldValue) => {
  if (
    detailInfo.value?.one_video_info.some((e) => oldValue.map((f) => f.video_f_path).includes(e.video_f_path)) &&
    !detailInfo.value?.one_video_info.some((e) => val.map((f) => f.video_f_path).includes(e.video_f_path))
  ) {
    getDetailInfo();
  }
});

onMounted(() => {
  getPosterInfo();
  getDetailInfo();
});
</script>

<style lang="scss" scoped>
.tv-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  border-radius: var(--csf-radius-md);
  border: 1px solid var(--csf-border-subtle);
  background: var(--csf-surface);
  transition: border-color 0.2s ease;
}

.tv-card:hover {
  border-color: var(--csf-primary-ring);
}

.tv-card__cover {
  position: relative;
  padding: 8px;
}

/* 内置字幕角标：压在封面左上角，不占用卡片正文空间 */
.tv-card__embedded {
  position: absolute;
  top: 16px;
  left: 16px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: calc(100% - 32px);
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--csf-surface-strong);
  color: var(--csf-info);
  font-size: 11px;
  font-weight: 600;
  line-height: 1.4;
  white-space: nowrap;
}

.tv-card__embedded-text {
  overflow: hidden;
  text-overflow: ellipsis;
}

.tv-card__cover-placeholder,
.tv-card__image {
  width: 100%;
  height: 240px;
  border-radius: var(--csf-radius-sm);
  background: linear-gradient(180deg, var(--csf-bg-muted) 0%, var(--csf-bg-sunken) 100%);
}

.tv-card__body {
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1 1 auto;
  padding: 0 10px 12px;
}

.tv-card__title {
  min-height: 42px;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.tv-card__footer {
  display: grid;
  gap: 8px;
  margin-top: auto;
}

/* 状态胶囊本身就是入口：点击打开剧集详情 */
.tv-card__detail-trigger {
  cursor: pointer;
}

.tv-card__detail-trigger :deep(> span) {
  display: flex;
}

.tv-card__detail-trigger:hover .tv-card__count {
  box-shadow: var(--csf-shadow-focus-ring);
}

.tv-card__count {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 30px;
  padding: 0 10px;
  border-radius: 999px;
  background: var(--csf-bg);
  color: var(--csf-text-subtle);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  flex: 0 0 auto;
}

.tv-card__count.has-subtitle {
  background: var(--csf-success-soft);
  color: var(--csf-success-text);
}

.tv-card__count-text {
  white-space: nowrap;
}

/* 上传单独一行放最底部：浅主色底 + 撑满，和上面的图标行区分开 */
.tv-card__upload {
  border-radius: var(--csf-radius-sm);
  background: var(--csf-primary-soft);
}

.tv-card__upload :deep(.q-btn) {
  width: 100%;
  min-height: 36px;
  padding: 0 var(--csf-space-3);
  font-size: 14px;
}

.tv-card__upload :deep(.q-icon) {
  font-size: 18px;
}

.text-ellipsis-line-2 {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

@media (max-width: 599px) {
  .tv-card__cover-placeholder,
  .tv-card__image {
    height: 220px;
  }

  .tv-card__body {
    gap: 10px;
    padding: 0 10px 12px;
  }

  .tv-card__title {
    min-height: 40px;
    font-size: 14px;
  }
}
</style>

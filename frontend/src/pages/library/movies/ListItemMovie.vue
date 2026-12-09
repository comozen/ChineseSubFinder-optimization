<template>
  <q-card flat class="movie-card">
    <div class="movie-card__cover">
      <div v-if="!posterInfo?.url" :style="{ height: coverHeight }" class="movie-card__cover-placeholder"></div>
      <q-img
        v-else
        :src="getUrl(posterInfo.url)"
        class="movie-card__image"
        no-spinner
        :style="{ height: coverHeight }"
        fit="cover"
      />

      <div v-if="embeddedSubs.length > 0" class="movie-card__embedded" :title="embeddedTitle">
        <q-icon name="closed_caption" size="13px" />
        <span class="movie-card__embedded-text">内置 {{ embeddedSubs.length }}</span>
      </div>
    </div>

    <div class="movie-card__body">
      <div class="movie-card__title text-ellipsis-line-2" :title="data.name">{{ data.name }}</div>

      <div class="movie-card__meta">
        <div
          class="movie-card__status"
          :class="{ 'has-subtitle': hasSubtitle, 'is-clickable': hasAnySubtitle || embeddedSubs.length > 0 }"
          :title="statusTitle"
          @click="openSubList"
        >
          <q-icon :name="hasSubtitle ? 'subtitles' : 'subtitles_off'" size="16px" />
          <span>{{ hasSubtitle ? '已匹配字幕' : '待补字幕' }}</span>
        </div>

        <div class="movie-card__meta-actions">
          <btn-dialog-preview-video
            v-if="hasSubtitle"
            :subtitle-url-list="detialInfo?.sub_url_list"
            :video-url="detialInfo?.video_url"
            :path="data.video_f_path"
          />

          <btn-dialog-search-subtitle :path="props.data.video_f_path" is-movie />
        </div>
      </div>

      <div class="movie-card__upload">
        <btn-upload-subtitle :path="data.video_f_path" />
      </div>
    </div>

    <panel-subtitle-list
      v-model="showSubList"
      :video-path="data.video_f_path"
      :video-name="data.name"
      :sub-url-list="detialInfo?.sub_url_list ?? []"
      :sub-f-path-list="detialInfo?.sub_f_path_list ?? []"
      :embedded-subs="embeddedSubs"
      @preview="openSubtitlePreview"
      @preview-embedded="openEmbeddedPreview"
      @changed="getDetailInfo"
    />

    <dialog-subtitle-text v-model="showSubtitlePreview" :url="previewSubtitleUrl" />

    <dialog-subtitle-text v-model="showEmbeddedPreview" :content="embeddedPreviewContent" :name="embeddedPreviewName" />
  </q-card>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue';
import LibraryApi from 'src/api/LibraryApi';
import { SystemMessage } from 'src/utils/message';
import { getUrl, subtitleUploadList } from 'pages/library/use-library';
import BtnUploadSubtitle from 'pages/library/BtnUploadSubtitle';
import BtnDialogPreviewVideo from 'pages/library/BtnDialogPreviewVideo';
import BtnDialogSearchSubtitle from 'pages/library/BtnDialogSearchSubtitle';
import DialogSubtitleText from 'pages/library/DialogSubtitleText';
import PanelSubtitleList from 'pages/library/PanelSubtitleList';
import { hasNonDanmakuSub, embeddedSubName, embeddedSubTitle } from 'src/utils/subtitle';

const props = defineProps({
  data: Object,
  coverHeight: {
    type: String,
    default: '200px',
  },
});

const posterInfo = ref(null);
const detialInfo = ref(null);

const getPosterInfo = async () => {
  const [res] = await LibraryApi.getMoviePoster({
    name: props.data.name,
    main_root_dir_f_path: props.data.main_root_dir_f_path,
    video_f_path: props.data.video_f_path,
  });
  posterInfo.value = res;
};

const getDetailInfo = async () => {
  const [res] = await LibraryApi.getMovieDetail({
    name: props.data.name,
    main_root_dir_f_path: props.data.main_root_dir_f_path,
    video_f_path: props.data.video_f_path,
  });
  detialInfo.value = res;
};

const hasSubtitle = computed(() => hasNonDanmakuSub(detialInfo.value?.sub_url_list));
const hasAnySubtitle = computed(() => (detialInfo.value?.sub_url_list?.length ?? 0) > 0);
const embeddedSubs = computed(() => detialInfo.value?.embedded_subs ?? []);
const embeddedTitle = computed(() => embeddedSubs.value.map(embeddedSubTitle).join('\n'));
const statusTitle = computed(() => {
  if (hasSubtitle.value) {
    return '点击查看已有字幕';
  }
  if (hasAnySubtitle.value) {
    return '仅有弹幕，点击查看';
  }
  return embeddedSubs.value.length > 0 ? '只有内置字幕，点击查看' : '没有字幕';
});

const showSubList = ref(false);

const openSubList = () => {
  if (hasAnySubtitle.value === false && embeddedSubs.value.length === 0) {
    return;
  }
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

const openEmbeddedPreview = async (sub) => {
  const [res, err] = await LibraryApi.getEmbeddedSubContent({
    video_f_path: props.data.video_f_path,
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

watch(subtitleUploadList, (val, oldVal) => {
  const prev = oldVal ?? [];
  if (
    (val.find((e) => e.video_f_path === props.data.video_f_path) &&
      !prev.find((e) => e.video_f_path === props.data.video_f_path)) ||
    (!val.find((e) => e.video_f_path === props.data.video_f_path) &&
      prev.find((e) => e.video_f_path === props.data.video_f_path))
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
.movie-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  border-radius: var(--csf-radius-md);
  border: 1px solid var(--csf-border-subtle);
  background: var(--csf-surface);
  transition: border-color 0.2s ease;
}

.movie-card:hover {
  border-color: var(--csf-primary-ring);
}

.movie-card__cover {
  position: relative;
  padding: 8px;
}

/* 内置字幕角标：压在封面左上角，不占用卡片正文空间 */
.movie-card__embedded {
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

.movie-card__embedded-text {
  overflow: hidden;
  text-overflow: ellipsis;
}

.movie-card__cover-placeholder,
.movie-card__image {
  width: 100%;
  border-radius: var(--csf-radius-sm);
  background: linear-gradient(180deg, var(--csf-bg-muted) 0%, var(--csf-bg-sunken) 100%);
}

.movie-card__body {
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1 1 auto;
  padding: 0 10px 12px;
}

.movie-card__title {
  min-height: 42px;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.movie-card__meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.movie-card__status {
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

.movie-card__status.has-subtitle {
  background: var(--csf-success-soft);
  color: var(--csf-success-text);
}

/* 有字幕时胶囊本身就是入口：点击弹出字幕列表 */
.movie-card__status.is-clickable {
  cursor: pointer;
  transition: box-shadow 0.2s ease;
}

.movie-card__status.is-clickable:hover {
  box-shadow: var(--csf-shadow-focus-ring);
}

/* 图标操作行：所有入口统一成同尺寸圆形图标，悬停反馈一致 */
/* 预览/搜索两个图标按钮贴在状态徽章右侧 */
.movie-card__meta-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}

.movie-card__meta-actions :deep(.q-btn) {
  width: 32px;
  height: 32px;
  min-height: 32px;
  padding: 0;
  border-radius: 50%;
}

.movie-card__meta-actions :deep(.q-btn .q-icon) {
  font-size: 18px;
}

/* 上传单独一行放最底部：浅主色底 + 撑满，和上面一排扁平图标区分开 */
.movie-card__upload {
  margin-top: auto;
}

.movie-card__upload :deep(.q-btn) {
  width: 100%;
}

.text-ellipsis-line-2 {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

@media (max-width: 599px) {
  .movie-card__body {
    gap: 10px;
    padding: 0 10px 12px;
  }

  .movie-card__title {
    min-height: 40px;
    font-size: 14px;
  }
}
</style>

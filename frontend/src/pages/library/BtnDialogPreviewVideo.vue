<template>
  <q-btn color="primary" icon="smart_display" flat dense v-bind="$attrs" @click="handleBtnClick" title="预览" />

  <q-dialog
    v-model="visible"
    transition-show="slide-up"
    transition-hide="slide-down"
    @before-show="handleBeforeShow"
    @hide="stopPlayback"
  >
    <q-card class="preview-dialog">
      <q-card-section class="preview-dialog__header">
        <div class="preview-dialog__heading">
          <div class="preview-dialog__title">{{ fileName }}</div>

          <div v-if="subtitleUrlList.length" class="preview-dialog__sub">
            <span class="preview-dialog__sub-name" title="点击切换字幕" @click="showSelectSubtitleDialog">
              字幕：{{ selectedSubName }}
            </span>

            <q-btn flat dense round icon="remove" title="缩小字幕" @click="stepSubFontSize(-1)" />
            <span class="preview-dialog__sub-size">{{ subFontSize }}px</span>
            <q-btn flat dense round icon="add" title="放大字幕" @click="stepSubFontSize(1)" />

            <span v-if="subLoadError" class="text-negative">{{ subLoadError }}</span>
          </div>
        </div>

        <q-btn icon="close" flat round dense v-close-popup title="关闭" />
      </q-card-section>

      <q-separator />

      <q-card-section class="preview-dialog__body">
        <div v-if="playError" class="preview-dialog__error">
          <q-icon name="error_outline" size="3rem" color="negative" />
          <div class="text-body1">当前浏览器无法直接播放这个文件</div>
          <div class="text-muted">{{ playError }}</div>
        </div>

        <div v-else class="preview-dialog__stage">
          <artplayer
            class="preview-dialog__player"
            :option="artOption"
            @get-instance="handleGetArtInstance"
          ></artplayer>

          <div v-if="activeTexts.length" class="preview-dialog__subtitle" :style="{ fontSize: `${subFontSize}px` }">
            <p v-for="(text, index) in activeTexts" :key="index">{{ text }}</p>
          </div>
        </div>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup>
import { computed, ref } from 'vue';
import { LocalStorage, useQuasar } from 'quasar';
import Artplayer from 'components/Artplayer';
import { getUrl } from 'pages/library/use-library';
import { decodeSubtitle, parseSubtitle, subTimeToSeconds } from 'src/utils/subtitle';

const $q = useQuasar();

const props = defineProps({
  path: String,
  videoUrl: String,
  onBtnClick: Function,
  subtitleUrlList: {
    type: Array,
    default: () => [],
  },
});

const SUB_FONT_SIZES = [20, 24, 28, 32, 38, 44];

const visible = ref(false);
const artInstance = ref(null);
const selectedSub = ref('');
const playError = ref('');
const subLoadError = ref('');
const cues = ref([]);
const activeTexts = ref([]);
const subFontSize = ref(Number(LocalStorage.getItem('previewSubFontSize')) || 28);

const fileName = computed(() => (props.path ?? '').split(/\/|\\/).pop());
const selectedSubName = computed(() => (selectedSub.value ?? '').split(/\/|\\/).pop());

const updateActiveTexts = () => {
  const time = artInstance.value?.video?.currentTime ?? 0;
  activeTexts.value = cues.value
    .filter((cue) => cue.start <= time && time < cue.end)
    .map((cue) => cue.text)
    .filter((text) => text !== '');
};

const loadSubtitle = async (url) => {
  subLoadError.value = '';
  activeTexts.value = [];

  if (!url) {
    cues.value = [];
    return;
  }

  try {
    const res = await fetch(getUrl(url));
    if (res.ok === false) {
      throw new Error(`HTTP ${res.status}`);
    }
    const name = url.split(/\/|\\/).pop();
    cues.value = parseSubtitle(decodeSubtitle(await res.arrayBuffer()), name).map((cue) => ({
      start: subTimeToSeconds(cue.start),
      end: subTimeToSeconds(cue.end),
      text: cue.text,
    }));

    if (cues.value.length === 0) {
      subLoadError.value = '没有解析到字幕内容';
    }
  } catch (e) {
    cues.value = [];
    subLoadError.value = `字幕加载失败：${e.message}`;
  }

  updateActiveTexts();
};

const showSelectSubtitleDialog = () => {
  $q.dialog({
    title: '选择字幕',
    style: 'width: 800px',
    options: {
      type: 'radio',
      model: selectedSub.value,
      items: props.subtitleUrlList.map((e) => ({ label: e.split(/\/|\\/).pop(), value: e })),
    },
    cancel: true,
    persistent: true,
  }).onOk((data) => {
    if (data === selectedSub.value) {
      return;
    }
    selectedSub.value = data;
    loadSubtitle(data);
  });
};

// 字幕由组件自己解析并按 currentTime 叠加渲染，不走 Artplayer 的 track 管线
const artOption = computed(() => ({
  autoplay: true,
  autoSize: true,
  url: getUrl(props.videoUrl),
  controls:
    props.subtitleUrlList.length === 0
      ? []
      : [
          {
            disable: false,
            name: 'button',
            index: 10,
            position: 'right',
            html: '选择字幕',
            tooltip: '选择字幕',
            style: { color: 'var(--csf-primary)' },
            click() {
              showSelectSubtitleDialog();
            },
          },
        ],
}));

const handleBtnClick = () => {
  if (props.onBtnClick) {
    props.onBtnClick((flag) => {
      if (flag) {
        visible.value = true;
      }
    });
  } else {
    visible.value = true;
  }
};

const describeMediaError = (error) => {
  switch (error?.code) {
    case 1:
      return '播放被中止';
    case 2:
      return '读取视频文件失败';
    case 3:
      return '解码失败，浏览器不支持该编码';
    case 4:
      return '浏览器不支持该封装或编码（常见于 MKV、HEVC、杜比音轨）';
    default:
      return '未知错误';
  }
};

const stepSubFontSize = (step) => {
  const index = Math.max(SUB_FONT_SIZES.indexOf(subFontSize.value), 0);
  const next = SUB_FONT_SIZES[Math.min(Math.max(index + step, 0), SUB_FONT_SIZES.length - 1)];
  if (next === subFontSize.value) {
    return;
  }

  subFontSize.value = next;
  LocalStorage.set('previewSubFontSize', next);
};

const handleGetArtInstance = (instance) => {
  artInstance.value = instance;

  instance.video?.addEventListener('error', () => {
    playError.value = describeMediaError(instance.video.error);
  });
  instance.video?.addEventListener('timeupdate', updateActiveTexts);
  instance.video?.addEventListener('seeked', updateActiveTexts);

  updateActiveTexts();
};

// 关闭时立刻中止视频请求：只 destroy 播放器不保证马上断掉已经发出的 Range 请求，
// 残留连接会占着同域并发连接数，让其它接口请求排队
const stopPlayback = () => {
  const video = artInstance.value?.video;
  if (!video) {
    return;
  }
  video.pause();
  video.removeAttribute('src');
  video.load();
};

const handleBeforeShow = () => {
  playError.value = props.videoUrl ? '' : '没有拿到视频直链，媒体目录可能没有挂载到静态路由';
  selectedSub.value = props.subtitleUrlList?.[0] ?? '';
  loadSubtitle(selectedSub.value);
};
</script>

<style scoped lang="scss">
/* Quasar 给非全屏弹层加了 max-width: 560px（.q-dialog__inner--minimized > div），
   选择器带上 .q-dialog__inner 才压得过它 */
.q-dialog__inner .preview-dialog {
  width: min(94vw, 1280px);
  max-width: min(94vw, 1280px);
}

.preview-dialog__header {
  display: flex;
  align-items: flex-start;
  gap: var(--csf-space-3);
  padding: var(--csf-space-4) var(--csf-space-5);
}

.preview-dialog__heading {
  flex: 1 1 auto;
  min-width: 0;
}

.preview-dialog__title {
  font-size: 16px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--csf-text);
}

.preview-dialog__sub {
  display: flex;
  align-items: center;
  gap: var(--csf-space-1);
  margin-top: var(--csf-space-1);
  font-size: 12px;
  color: var(--csf-text-muted);
}

.preview-dialog__sub-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}

.preview-dialog__sub-name:hover {
  color: var(--csf-primary);
}

.preview-dialog__sub-size {
  min-width: 40px;
  text-align: center;
}

.preview-dialog__body {
  padding: var(--csf-space-3) var(--csf-space-5) var(--csf-space-5);
}

.preview-dialog__stage {
  position: relative;
}

/* 播放器宽度跟随弹层，高度按 16:9 预留，实际比例由 Artplayer 的 autoSize 在容器内对齐 */
.preview-dialog__player {
  width: 100%;
  aspect-ratio: 16 / 9;
  max-height: 70vh;
}

/* Artplayer 根节点是 z-index: 20 的层叠上下文，字幕层作为兄弟节点必须高于它才不会被盖住 */
.preview-dialog__subtitle {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 64px;
  z-index: 30;
  padding: 0 var(--csf-space-5);
  color: #fff;
  line-height: 1.3;
  text-align: center;
  text-shadow: #000 1px 0 1px, #000 0 1px 1px, #000 -1px 0 1px, #000 0 -1px 1px;
  pointer-events: none;
}

.preview-dialog__subtitle p {
  margin: 4px 0 0;
  white-space: pre-wrap;
  word-break: break-word;
}

.preview-dialog__error {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--csf-space-2);
  padding: var(--csf-space-8) 0;
  text-align: center;
}
</style>

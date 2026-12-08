<template><div ref="artRef"></div></template>
<script setup>
import Artplayer from 'artplayer';
import { nextTick, onBeforeUnmount, onMounted, ref, watchEffect } from 'vue';

const props = defineProps({
  option: { type: Object, required: true },
});

const emit = defineEmits(['get-instance']);

const instance = ref(null);
const artRef = ref(null);
let currentUrl = null;

// 销毁前先清空 src 并 load()，让浏览器立刻中止仍在进行的视频 Range 请求。
// 否则这些连接会继续占着同域的并发连接数，把其它接口请求挤在后面排队。
const stopVideo = () => {
  const video = instance.value?.video;
  if (!video) {
    return;
  }
  video.pause();
  video.removeAttribute('src');
  video.load();
};

const setup = () => {
  instance.value = new Artplayer({
    ...props.option,
    container: artRef.value,
  });
  nextTick(() => {
    emit('get-instance', instance.value);
  });
};

watchEffect(() => {
  const url = props.option?.url;
  // 只有直链变了才重建播放器，字幕列表变化不重建（否则会多发一轮视频请求）
  if (url === currentUrl) {
    return;
  }
  currentUrl = url;
  if (instance.value) {
    stopVideo();
    instance.value.destroy();
    instance.value = null;
  }
  if (artRef.value) {
    setup();
  }
});

onMounted(() => {
  currentUrl = props.option?.url;
  setup();
});

onBeforeUnmount(() => {
  stopVideo();
  instance.value?.destroy();
  instance.value = null;
});
</script>

<template>
  <q-btn label="更新媒体库" color="primary" icon="refresh" @click="confirm" :loading="refreshCacheLoading">
    <template v-slot:loading>
      <q-spinner-hourglass class="on-left" />
      更新媒体库中...
    </template>
  </q-btn>
</template>

<script setup>
import { refreshCacheLoading, refreshLibrary } from 'pages/library/use-library';
import { useQuasar } from 'quasar';

const $q = useQuasar();

const confirm = () => {
  $q.dialog({
    title: '更新媒体库',
    message:
      '重新扫描电影和剧集目录，建立媒体库列表。这个是一个长耗时任务，请在有手动的需求下操作。暂时不支持动态更新，需要手动执行完整的扫描。',
    persistent: true,
    ok: '确定',
    cancel: '取消',
  })
    .onOk(() => {
      refreshLibrary();
    })
    .onCancel(() => {
      // console.log('>>>> Cancel')
    });
};
</script>

<template>
  <router-view />
</template>
<script setup>
import { systemState } from 'src/store/systemState';
import { watch } from 'vue';
import { useAppStatusLoading } from 'src/composables/use-app-status-loading';

const { startLoading } = useAppStatusLoading();

watch(
  () => systemState.systemInfo?.is_setup,
  (val) => {
    if (val) {
      startLoading();
    }
  }
);
</script>

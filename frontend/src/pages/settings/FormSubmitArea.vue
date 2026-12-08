<template>
  <div class="submit-bar">
    <div class="submit-bar__group">
      <q-btn :disable="isJobRunning" label="保存" color="primary" type="submit" :loading="submitting" icon="save" />
      <q-btn :disable="isJobRunning" label="重置" outline color="primary" @click="resetForm" icon="restart_alt" />
    </div>

    <div class="submit-bar__group submit-bar__group--right">
      <export-setting-btn-dialog />
    </div>
  </div>
</template>

<script setup>
import { resetForm, submitting } from 'pages/settings/use-settings';
import ExportSettingBtnDialog from 'pages/settings/BtnDialogExportSetting';
import { isJobRunning } from 'src/store/systemState';
</script>

<style scoped lang="scss">
.submit-bar {
  position: sticky;
  bottom: var(--csf-space-2);
  z-index: 10;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: var(--csf-space-2);
  padding: var(--csf-space-3) var(--csf-space-4);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-surface-strong);
  backdrop-filter: blur(14px);
  box-shadow: var(--csf-shadow-sm);
}

.submit-bar__group {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.submit-bar__group--right {
  margin-left: auto;
}
</style>

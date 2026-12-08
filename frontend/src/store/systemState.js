import { computed, reactive } from 'vue';
import SystemApi from 'src/api/SystemApi';

export const systemState = reactive({
  systemInfo: null,
  preJobStatus: null,
});

export const getInfo = async () => {
  const [res] = await SystemApi.getInfo();
  systemState.systemInfo = res;
};

export const isRunningInDocker = computed(() => systemState.systemInfo?.is_running_in_docker);

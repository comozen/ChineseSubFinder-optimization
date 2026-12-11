import { onMounted, reactive } from 'vue';
import CommonApi from 'src/api/CommonApi';
import { SystemMessage } from 'src/utils/message';

export const setupState = reactive({
  defaultSettings: null,
  form: {
    username: '',
    password: '',
    confirmPassword: '',
    movieFolder: [''],
    seriesFolder: [''],
    mediaServer: '',
    mediaServerConfig: {
      url: '',
      apiKey: '',
      limitCount: 3000,
    },
  },
});

const getDefaultSettings = async () => {
  const [res, err] = await CommonApi.getDefaultSettings();
  if (err !== null) {
    SystemMessage.error(err.message);
    return;
  }
  setupState.defaultSettings = res;
};

export const useSetup = () => {
  onMounted(() => {
    getDefaultSettings();
  });
};

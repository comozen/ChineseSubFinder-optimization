<template>
  <div class="csf-field-group">
    <!-- 编码转换 -->
    <div class="csf-field-row csf-field-row--toggle csf-field-row--expandable">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">自动转换字幕文件编码</div>
        <div class="csf-field-row__hint">自动转换到目标编码。如果不是特殊情况，不建议开启，仅对新下载字幕生效。</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.auto_change_sub_encode.enable" />
      </div>

      <div v-if="form.auto_change_sub_encode.enable" class="csf-field-row__extra">
        <div class="encode-settings">
          <q-option-group
            v-model="form.auto_change_sub_encode.des_encode_type"
            :options="encodeTypeOptions"
            type="radio"
            inline
            dense
            class="csf-option-group"
          />

          <div class="csf-field-sub">
            <div class="encode-settings__header">
              <div>
                <div class="csf-field-row__title">简繁字幕互转</div>
                <div class="csf-field-row__hint">仅在转码目标为 UTF-8 时生效，作为下载后附加处理。</div>
              </div>
              <q-toggle :disable="!isChsChtChangerEnable" v-model="form.chs_cht_changer.enable" />
            </div>

            <q-option-group
              v-if="form.chs_cht_changer.enable"
              v-model="form.chs_cht_changer.des_chinese_language_type"
              :options="convertLangOptions"
              type="radio"
              inline
              dense
              :disable="!isChsChtChangerEnable"
              class="csf-option-group"
            />
          </div>
        </div>
      </div>
    </div>

    <!-- 远程 Chrome -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">远程 Chrome</div>
        <div class="csf-field-row__hint">
          只在你明确需要把浏览器抓取放到另一台机器执行时才启用。默认字幕链路不依赖这组配置。
        </div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.remote_chrome_settings.enable" />
      </div>
    </div>

    <template v-if="form.remote_chrome_settings.enable">
      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">远程 Chrome DevTools 地址</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.remote_chrome_settings.remote_docker_url"
            placeholder="ws://192.168.xx.xx:9222"
            standout
            dense
            :rules="[(val) => (form.remote_chrome_settings.enable && !!val) || '不能为空']"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">远程用户数据目录</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.remote_chrome_settings.remote_user_data_dir"
            placeholder="/mnt/share/tmp"
            standout
            dense
          />
        </div>
      </div>
    </template>

    <!-- 本地 Chrome -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">{{ localChromeLabel }}</div>
        <div class="csf-field-row__hint">{{ localChromeCaption }}</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.local_chrome_settings.enabled" />
      </div>
    </div>

    <q-banner v-if="form.local_chrome_settings.enabled" dense class="csf-banner">
      {{ localChromeEnabledNote }}
    </q-banner>

    <!-- LLM 回退 -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">LLM 英文转中文字幕回退链</div>
        <div class="csf-field-row__hint">只在原生中文字幕失败后触发。启用后以下 6 项必填。</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.llm_subtitle_fallback.enable" />
      </div>
    </div>

    <template v-if="form.llm_subtitle_fallback.enable">
      <q-banner v-if="isRunningInDocker" dense class="csf-banner">
        Docker 默认使用内置 Python、ddddocr 和 Subflow，无需填写运行时路径。
      </q-banner>

      <div v-for="field in llmRequiredFields" :key="field.key" class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">{{ field.label }}</div>
          <div class="csf-field-row__hint">{{ field.hint }}</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.llm_subtitle_fallback[field.key]"
            :type="field.type || 'text'"
            :placeholder="field.placeholder"
            standout
            dense
            :rules="[llmRequiredRule(field.label)]"
          />
        </div>
      </div>

      <template v-if="showLLMRuntimeInputs">
        <div v-for="field in llmRuntimeFields" :key="field.key" class="csf-field-row">
          <div class="csf-field-row__label">
            <div class="csf-field-row__title">{{ field.label }}</div>
            <div class="csf-field-row__hint">{{ field.hint }}</div>
          </div>
          <div class="csf-field-row__control">
            <q-input v-model="form.llm_subtitle_fallback[field.key]" :placeholder="field.placeholder" standout dense />
          </div>
        </div>
      </template>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">翻译风格</div>
          <div class="csf-field-row__hint">可选，留空则只使用内置固定提示词。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input v-model="form.llm_subtitle_fallback.translate_style" standout dense />
        </div>
      </div>

      <div class="csf-field-row csf-field-row--toggle">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">仅在无中文候选时触发</div>
          <div class="csf-field-row__hint">默认就是这个策略，这里保留显式开关。</div>
        </div>
        <div class="csf-field-row__control csf-field-row__control--inline">
          <q-toggle v-model="form.llm_subtitle_fallback.only_when_no_chinese_candidate" />
        </div>
      </div>

      <div class="csf-field-row csf-field-row--toggle">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">保留英文源字幕副本</div>
        </div>
        <div class="csf-field-row__control csf-field-row__control--inline">
          <q-toggle v-model="form.llm_subtitle_fallback.keep_english_source_copy" />
        </div>
      </div>
    </template>

    <!-- API key -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">API key</div>
        <div class="csf-field-row__hint">
          本程序提供了一组面向开发者的接口，通过 API key 鉴权。接口说明见
          <a :href="apiKeyDocUrl" class="text-primary" target="_blank">开发文档</a>。
        </div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.api_key_settings.enabled" />
      </div>
    </div>

    <template v-if="form.api_key_settings.enabled">
      <div class="csf-field-row csf-field-row--action">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">访问密钥</div>
          <div class="csf-field-row__hint">重新生成后旧密钥立即失效。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input v-model="form.api_key_settings.key" standout dense :rules="[(val) => !!val || '不能为空']" readonly>
            <template #append>
              <copy-to-clipboard-btn v-if="form.api_key_settings.key" :text="form.api_key_settings.key" size="sm" />
            </template>
          </q-input>
        </div>
        <div class="csf-field-row__action">
          <q-btn label="重新生成密钥" color="primary" size="sm" @click="generateApiKey" />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import { toRefs } from '@vueuse/core';
import CopyToClipboardBtn from 'components/CopyToClipboardBtn';
import { formModel } from 'pages/settings/use-settings';
import {
  AUTO_CONVERT_LANG_NAME_MAP,
  DESC_ENCODE_TYPE_NAME_MAP,
  DESC_ENCODE_TYPE_UTF8,
} from 'src/constants/SettingConstants';
import { isRunningInDocker } from 'src/store/systemState';

const { experimental_function: form } = toRefs(formModel);

const isChsChtChangerEnable = computed(
  () =>
    formModel.experimental_function.auto_change_sub_encode?.enable &&
    formModel.experimental_function.auto_change_sub_encode?.des_encode_type === DESC_ENCODE_TYPE_UTF8
);

// 单选组统一走 q-option-group，选项由常量映射生成
const encodeTypeOptions = Object.keys(DESC_ENCODE_TYPE_NAME_MAP).map((k) => ({
  label: DESC_ENCODE_TYPE_NAME_MAP[k],
  value: Number(k),
}));

const convertLangOptions = Object.keys(AUTO_CONVERT_LANG_NAME_MAP).map((k) => ({
  label: AUTO_CONVERT_LANG_NAME_MAP[k],
  value: Number(k),
}));

const showLLMRuntimeInputs = computed(() => !isRunningInDocker.value);
const localChromeLabel = computed(() => (isRunningInDocker.value ? '内置 Chrome' : '本地 Chrome'));
const localChromeCaption = computed(() =>
  isRunningInDocker.value
    ? 'Docker 一键部署默认直接启动镜像内置 Chrome。'
    : '开启后使用本机可用的 Chrome 处理依赖浏览器的流程。'
);
const localChromeEnabledNote = computed(() =>
  isRunningInDocker.value ? '当前环境不需要额外安装浏览器，也不需要填写路径。' : '当前环境会直接使用本机可用的 Chrome。'
);

// LLM 必填字段：统一描述，避免 6 段重复模板
const llmRequiredFields = [
  { key: 'provider', label: '服务提供方', hint: '供应商标识', placeholder: 'gemini' },
  { key: 'base_url', label: '接口地址', hint: 'Gemini 兼容地址', placeholder: 'https://api.deepseek.com' },
  { key: 'api_key', label: 'API key', hint: '访问密钥', placeholder: 'sk-...', type: 'password' },
  { key: 'model', label: '模型', hint: '模型名', placeholder: 'gemini-2.5-flash' },
  { key: 'source_language', label: '源语言', hint: '输入语言' },
  { key: 'target_language', label: '目标语言', hint: '输出语言' },
];

// 仅本地源码运行时需要
const llmRuntimeFields = [
  {
    key: 'python_executable',
    label: 'Python 可执行文件',
    hint: '本地源码运行时才需要；Docker 一键部署下不会用到这个输入框。',
    placeholder: '留空则自动探测 Python',
  },
  {
    key: 'subflow_root_dir',
    label: 'Subflow 根目录',
    hint: '本地源码运行时才需要；Docker 一键部署默认直接使用镜像内置的 bundled Subflow。',
    placeholder: '留空则自动探测 bundled subflow',
  },
  {
    key: 'log_dir',
    label: '日志目录',
    hint: 'LLM 翻译任务的临时日志和输出会写到这里。',
    placeholder: '留空则使用默认日志目录',
  },
];

const apiKeyDocUrl = [
  'https://github.com/ChineseSubFinder/ChineseSubFinder/blob/docs/DesignFile/',
  'ApiKey%E8%AE%BE%E8%AE%A1/ApiKey%E8%AE%BE%E8%AE%A1.md',
].join('');

const generateUuid = () =>
  'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    // eslint-disable-next-line no-bitwise
    const r = (Math.random() * 16) | 0;
    // eslint-disable-next-line no-bitwise
    const v = c === 'x' ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });

const generateApiKey = () => {
  const uuid = generateUuid();
  formModel.experimental_function.api_key_settings.key = uuid;
};

const llmRequiredRule = (label) => (value) =>
  !formModel.experimental_function?.llm_subtitle_fallback?.enable ||
  String(value ?? '').trim().length > 0 ||
  `${label}必填`;
</script>

<style scoped lang="scss">
/* 输入留在控件列，操作按钮贴整行最右侧，与开关行的右对齐位置一致 */
.csf-field-row--action {
  grid-template-columns: var(--csf-field-label-width) minmax(0, 1fr) auto;
}

/* 输入框底部预留了校验提示空间，顶对齐才能和可见输入框齐平 */
.csf-field-row__action {
  align-self: start;
  justify-self: end;
}

/* 开关行下方的展开区：跨满两列，开关关闭时不占位 */
.csf-field-row__extra {
  grid-column: 1 / -1;
  min-width: 0;
}

.encode-settings {
  display: grid;
  gap: var(--csf-space-3);
  width: 100%;
}

.encode-settings__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--csf-space-4);
}

@media (max-width: 768px) {
  .csf-field-row--action {
    grid-template-columns: minmax(0, 1fr);
  }

  .csf-field-row__action {
    justify-self: start;
  }
}

@media (max-width: 599px) {
  .encode-settings__header {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>

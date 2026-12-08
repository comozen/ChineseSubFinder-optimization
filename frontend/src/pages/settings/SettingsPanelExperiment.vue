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

    <!-- 扩展名 -->
    <div class="csf-field-row">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">自定义视频扩展名</div>
        <div class="csf-field-row__hint">原生支持 mp4、mkv、rmvb、iso。</div>
      </div>
      <div class="csf-field-row__control">
        <div class="csf-list-editor">
          <div v-for="(item, i) in advanced.custom_video_exts" :key="`ext-${i}`" class="csf-list-editor__row">
            <q-input
              v-model="advanced.custom_video_exts[i]"
              class="csf-list-editor__input"
              standout
              dense
              lazy-rules
              :rules="[(val) => !!val || '不能为空']"
            />
            <q-btn
              icon="remove"
              color="negative"
              dense
              rounded
              size="xs"
              title="删除"
              @click="advanced.custom_video_exts.splice(i, 1)"
            ></q-btn>
          </div>
          <q-btn
            class="csf-list-editor__add csf-btn-soft"
            icon="add"
            label="添加一行"
            color="primary"
            dense
            flat
            @click="advanced.custom_video_exts.push('')"
          ></q-btn>
        </div>
      </div>
    </div>

    <!-- 字幕搜索站点 -->
    <div class="csf-field-row">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">字幕搜索站点</div>
        <div class="csf-field-row__hint">关键词用 %s 占位，留空则不显示搜索入口。</div>
      </div>
      <div class="csf-field-row__control">
        <div class="csf-list-editor">
          <div v-for="(item, i) in advanced.subtitle_search_sites" :key="`site-${i}`" class="csf-list-editor__row">
            <q-input
              v-model="advanced.subtitle_search_sites[i]"
              class="csf-list-editor__input"
              placeholder="https://example.com/search?q=%s"
              standout
              dense
              lazy-rules
              :rules="[(val) => !!val || '不能为空']"
            />
            <q-btn
              icon="remove"
              color="negative"
              dense
              rounded
              size="xs"
              title="删除"
              @click="advanced.subtitle_search_sites.splice(i, 1)"
            ></q-btn>
          </div>
          <q-btn
            class="csf-list-editor__add csf-btn-soft"
            icon="add"
            label="添加一行"
            color="primary"
            dense
            flat
            @click="advanced.subtitle_search_sites.push('')"
          ></q-btn>
        </div>
      </div>
    </div>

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

const { experimental_function: form, advanced_settings: advanced } = toRefs(formModel);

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

<template>
  <div class="csf-field-group">
    <!-- 代理 -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">启用代理</div>
        <div class="csf-field-row__hint">支持 HTTP 代理</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.proxy_settings.use_proxy" />
      </div>
    </div>

    <template v-if="form.proxy_settings.use_proxy">
      <div class="csf-field-row csf-field-row--stacked">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">代理服务器</div>
          <div class="csf-field-row__hint">协议、地址、端口与本地转发端口。</div>
        </div>
        <div class="csf-field-row__control">
          <div class="row q-col-gutter-md csf-grid-row">
            <div class="col-12 col-sm-6 col-md-3">
              <q-select
                v-model="form.proxy_settings.use_which_proxy_protocol"
                :options="proxyProtocolOptions"
                label="协议"
                standout
                dense
                emit-value
                map-options
              />
            </div>
            <div class="col-12 col-sm-6 col-md-3">
              <q-input v-model="form.proxy_settings.input_proxy_address" standout dense label="代理服务器" />
            </div>
            <div class="col-12 col-sm-6 col-md-3">
              <q-input v-model="form.proxy_settings.input_proxy_port" standout dense label="代理端口" />
            </div>
            <div class="col-12 col-sm-6 col-md-3">
              <q-input v-model="form.proxy_settings.local_http_proxy_server_port" standout dense label="本地端口" />
            </div>
          </div>
        </div>
      </div>

      <div class="csf-field-row csf-field-row--stacked">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">账号认证</div>
          <div class="csf-field-row__hint">代理服务器需要账号密码时开启。</div>
        </div>
        <div class="csf-field-row__control">
          <q-checkbox v-model="form.proxy_settings.need_pwd" left-label label="需要账号认证" />
          <div class="row q-col-gutter-md csf-grid-row">
            <div class="col-12 col-sm-6">
              <q-input
                :disable="!form.proxy_settings.need_pwd"
                v-model="form.proxy_settings.input_proxy_username"
                standout
                dense
                label="账号"
              />
            </div>
            <div class="col-12 col-sm-6">
              <q-input
                :disable="!form.proxy_settings.need_pwd"
                v-model="form.proxy_settings.input_proxy_password"
                standout
                dense
                label="密码"
              />
            </div>
          </div>
          <div class="csf-field-row__control--inline">
            <proxy-check-btn
              :settings="form.proxy_settings"
              label="测试代理服务"
              size="md"
              icon="bolt"
              color="primary"
            />
          </div>
        </div>
      </div>
    </template>

    <!-- 基础开关 -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">调试模式</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.debug_mode" />
      </div>
    </div>

    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">保存整季的缓存字幕</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.save_full_season_tmp_subtitles" />
      </div>
    </div>

    <!-- 字幕格式 -->
    <div class="csf-field-row">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">字幕格式下载优先级</div>
      </div>
      <div class="csf-field-row__control">
        <q-option-group
          v-model="form.sub_type_priority"
          :options="subTypePriorityOptions"
          type="radio"
          inline
          dense
          class="csf-option-group"
        />
      </div>
    </div>

    <div class="csf-field-row csf-field-row--stacked">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">字幕保存的命名格式</div>
      </div>
      <div class="csf-field-row__control">
        <div class="name-format-list">
          <div
            v-for="(v, k) in SUB_NAME_FORMAT_NAME_MAP"
            :key="k"
            class="name-format-row"
            :class="{ 'name-format-row--active': form.sub_name_formatter === ~~k }"
          >
            <div class="name-format-row__radio">
              <q-radio v-model="form.sub_name_formatter" :val="~~k" />
            </div>
            <div class="name-format-row__content">
              <div class="name-format-row__title">{{ v }}</div>
              <div class="name-format-row__caption">{{ subNameFormatDescMap[k] }}</div>
            </div>
          </div>
        </div>
        <q-banner dense class="csf-banner csf-banner--danger">
          修改此选项后需要重启容器。下次启动时会批量整理字幕命名，耗时可能较长。
        </q-banner>
      </div>
    </div>

    <!-- 跳过中文 -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">跳过中文电影</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.scan_logic.skip_chinese_movie" />
      </div>
    </div>

    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">跳过中文连续剧</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.scan_logic.skip_chinese_series" />
      </div>
    </div>

    <div v-if="SUB_NAME_FORMAT_EMBY === form.sub_name_formatter" class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">保存多字幕</div>
        <div class="csf-field-row__hint">每个视频下面保存每个网站找到的最佳字幕，需要选择 Emby 格式。</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.save_multi_sub" />
      </div>
    </div>

    <!-- 队列 -->
    <div class="csf-field-row csf-field-row--stacked">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">队列设置</div>
        <div class="csf-field-row__hint">任务重试、超时与下载时效。</div>
      </div>
      <div class="csf-field-row__control">
        <div class="row q-col-gutter-md csf-grid-row">
          <div class="col-12 col-sm-6 col-md-4">
            <q-input
              v-model.number="form.task_queue.max_retry_times"
              label="最大重试次数"
              standout
              dense
              :rules="[(val) => !!val || '不能为空']"
            />
          </div>
          <div class="col-12 col-sm-6 col-md-4">
            <q-input
              v-model.number="form.task_queue.one_job_time_out"
              label="任务的超时时间"
              standout
              dense
              suffix="秒"
              :rules="[(val) => !!val || '不能为空']"
            />
          </div>
          <div class="col-12 col-sm-6 col-md-4">
            <q-input
              v-model.number="form.task_queue.interval"
              label="下载任务之间的间隔时间"
              standout
              dense
              suffix="秒"
              :rules="[(val) => !!val || '不能为空']"
            />
          </div>
          <div class="col-12 col-sm-6 col-md-4">
            <q-input
              v-model.number="form.task_queue.expiration_time"
              label="下载时效（天）"
              standout
              dense
              suffix="天"
              :rules="[(val) => !!val || '不能为空']"
            />
          </div>
          <div class="col-12 col-sm-6 col-md-4">
            <q-input
              v-model.number="form.task_queue.download_sub_during_x_days"
              label="有内置字幕的视频下载时效"
              standout
              dense
              suffix="天"
              :rules="[(val) => !!val || '不能为空']"
            />
          </div>
          <div class="col-12 col-sm-6 col-md-4">
            <q-input
              v-model.number="form.task_queue.one_sub_download_interval"
              label="失败后重新下载的最小间隔"
              standout
              dense
              suffix="小时"
              :rules="[(val) => !!val || '不能为空']"
            />
          </div>
        </div>

        <q-banner dense class="csf-banner">
          「下载时效」指视频创建时间在此范围内才下载，否则标记为失败；「内置字幕时效」指创建超过该天数且已有
          内置中文字幕的视频不再下载。
        </q-banner>
      </div>
    </div>

    <div class="csf-field-row csf-field-row--stacked">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">检查公网 IP 的目标网站</div>
        <div class="csf-field-row__hint">目标网站必须直接返回 IP 字符串，多个站点用英文分号分隔。</div>
      </div>
      <div class="csf-field-row__control">
        <q-input v-model="form.task_queue.check_pulic_ip_target_site" standout dense />
        <q-banner dense class="csf-banner">
          程序内置了多组公网 IP 检测地址，只有默认站点失效时才需要手动填写。内置地址列表：<br />
          https://myip.biturl.top/;https://ip4.seeip.org/;https://ipecho.net/plain;<br />
          https://api-ipv4.ip.sb/ip;https://api.ipify.org/;http://myexternalip.com/raw
        </q-banner>
      </div>
    </div>

    <!-- 缓存 -->
    <div class="csf-field-row">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">下载缓存时长</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--split">
        <q-input
          standout
          dense
          type="number"
          min="1"
          label="时长"
          v-model.number="form.download_file_cache.ttl"
          :rules="downloadCacheTtlRules"
        />
        <q-select
          standout
          dense
          label="单位"
          :options="downloadCacheUnitOptions"
          emit-value
          map-options
          v-model="form.download_file_cache.unit"
        />
      </div>
    </div>

    <!-- 扩展名 -->
    <div class="csf-field-row csf-field-row--stacked">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">自定义视频扩展名</div>
        <div class="csf-field-row__hint">原生支持 mp4、mkv、rmvb、iso。</div>
      </div>
      <div class="csf-field-row__control">
        <div class="ext-editor">
          <div v-for="(item, i) in form.custom_video_exts" :key="i" class="ext-editor__row">
            <q-input v-model="form.custom_video_exts[i]" standout dense :rules="[(val) => !!val || '不能为空']" />
            <q-btn
              icon="remove"
              color="negative"
              dense
              rounded
              size="xs"
              title="删除"
              @click="form.custom_video_exts.splice(i, 1)"
            ></q-btn>
          </div>
          <div class="ext-editor__add">
            <q-btn
              icon="add"
              color="primary"
              dense
              rounded
              size="xs"
              title="新增"
              @click="form.custom_video_exts.push('')"
            ></q-btn>
          </div>
        </div>
      </div>
    </div>

    <!-- 时间轴 -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">自动校正字幕时间轴</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.fix_time_line" />
      </div>
    </div>

    <template v-if="form.fix_time_line">
      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">时间轴最大偏移</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model.number="formModel.timeline_fixer_settings.max_offset_time"
            type="number"
            standout
            dense
            suffix="秒"
            :rules="timelineMaxOffsetRules"
          />
        </div>
      </div>

      <div class="csf-field-row">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">时间轴最小偏移</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model.number="formModel.timeline_fixer_settings.min_offset"
            type="number"
            standout
            dense
            suffix="秒"
            step="0.1"
            :rules="timelineMinOffsetRules"
          />
        </div>
      </div>
    </template>

    <!-- TMDB -->
    <div class="csf-field-row csf-field-row--toggle">
      <div class="csf-field-row__label">
        <div class="csf-field-row__title">启用 TMDB API</div>
      </div>
      <div class="csf-field-row__control csf-field-row__control--inline">
        <q-toggle v-model="form.tmdb_api_settings.enable" />
      </div>
    </div>

    <template v-if="form.tmdb_api_settings.enable">
      <div class="csf-field-row csf-field-row--stacked">
        <div class="csf-field-row__label">
          <div class="csf-field-row__title">TMDB API key</div>
          <div class="csf-field-row__hint">对接的是 TMDB v3 接口，请使用 v3 的 ApiKey。</div>
        </div>
        <div class="csf-field-row__control">
          <q-input
            v-model="form.tmdb_api_settings.api_key"
            standout
            dense
            :rules="[(val) => (form.tmdb_api_settings.enable && !!val) || '不能为空']"
          />
          <q-checkbox
            v-model="form.tmdb_api_settings.use_alternate_base_url"
            label="使用备用的 TMDB API 地址"
            title="如果连接不上 TMDB API，可以尝试勾选这个选项"
          />
          <q-banner dense class="csf-banner csf-banner--warning"> 国内访问 TMDB API 可能需要代理。 </q-banner>
          <div class="csf-field-row__control--inline">
            <btn-check-tmdb-api />
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { watchEffect } from 'vue';
import {
  SUB_NAME_FORMAT_EMBY,
  SUB_NAME_FORMAT_NORMAL,
  SUB_NAME_FORMAT_NAME_MAP,
  SUB_TYPE_PRIORITY_NAME_MAP,
  PROXY_TYPE_NAME_MAP,
  SUB_NAME_VIDEO,
} from 'src/constants/SettingConstants';
import { formModel } from 'pages/settings/use-settings';
import { toRefs } from '@vueuse/core';
import ProxyCheckBtn from 'components/ProxyCheckBtn';
import BtnCheckTmdbApi from 'pages/settings/BtnCheckTmdbApi';

const subNameFormatDescMap = {
  [SUB_NAME_FORMAT_NORMAL]: '兼容性更好，AAA.zh.ass or AAA.zh.default.ass。',
  [SUB_NAME_FORMAT_EMBY]: 'AAA.chinese(简英,subhd).ass or AAA.chinese(简英,xunlei).default.ass。',
  [SUB_NAME_VIDEO]: '无语言描述后缀，AAA.ass or AAA.srt',
};

const timelineMaxOffsetRules = [
  (val) => Number.isFinite(val) || '请输入数字',
  (val) => val >= 1 || '不能小于 1',
  (val) => val <= 700 || '不能大于 700',
];

const timelineMinOffsetRules = [
  (val) => Number.isFinite(val) || '请输入数字',
  (val) => val > 0 || '必须大于 0',
  (val) => val <= 1 || '不能大于 1',
];

const downloadCacheUnitOptions = [
  { label: '天', value: 'day' },
  { label: '小时', value: 'hour' },
];

// 单选组统一走 q-option-group，选项由常量映射生成
const proxyProtocolOptions = Object.keys(PROXY_TYPE_NAME_MAP).map((e) => ({
  label: PROXY_TYPE_NAME_MAP[e],
  value: e,
}));

const subTypePriorityOptions = Object.keys(SUB_TYPE_PRIORITY_NAME_MAP).map((k) => ({
  label: SUB_TYPE_PRIORITY_NAME_MAP[k],
  value: Number(k),
}));

const downloadCacheTtlRules = [(val) => Number.isFinite(val) || '请输入数字', (val) => val > 0 || '必须大于 0'];

const { advanced_settings: form } = toRefs(formModel);

watchEffect(() => {
  const cache = formModel.advanced_settings?.download_file_cache;
  if (!cache) {
    return;
  }
  if (cache.unit === 'second') {
    const legacySeconds = Number(cache.ttl) || 0;
    const days = Math.round(legacySeconds / 86400);
    cache.unit = 'day';
    cache.ttl = days > 0 ? days : 180;
  }
});
</script>

<style scoped lang="scss">
/* 命名格式：单选 + 说明 */
.name-format-list {
  display: grid;
  gap: var(--csf-space-2);
  width: 100%;
}

.name-format-row {
  display: grid;
  grid-template-columns: 28px minmax(0, 1fr);
  align-items: start;
  gap: var(--csf-space-3);
  padding: var(--csf-space-3) var(--csf-space-4);
  border: 1px solid var(--csf-border-faint);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-surface);
}

.name-format-row--active {
  border-color: var(--csf-primary-soft-strong);
  background: var(--csf-primary-soft);
}

.name-format-row__radio {
  display: flex;
  justify-content: center;
}

.name-format-row__content {
  min-width: 0;
}

.name-format-row__title {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--csf-text);
}

.name-format-row__caption {
  margin-top: var(--csf-space-1);
  font-size: 12px;
  line-height: 1.5;
  color: var(--csf-text-muted);
  word-break: break-all;
}

/* 扩展名编辑器 */
.ext-editor {
  display: grid;
  gap: var(--csf-space-2);
  width: 100%;
}

.ext-editor__row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: var(--csf-space-3);
}

.ext-editor__add {
  justify-self: start;
}
</style>

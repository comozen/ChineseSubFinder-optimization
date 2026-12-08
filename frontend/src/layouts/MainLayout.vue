<template>
  <q-layout view="lHh Lpr lFf" class="app-layout">
    <q-header class="app-header">
      <q-toolbar class="app-toolbar">
        <div class="app-toolbar__left">
          <q-btn
            flat
            dense
            round
            icon="menu"
            aria-label="Menu"
            class="app-toolbar__menu"
            @click="leftDrawerOpen = !leftDrawerOpen"
          />
          <div class="app-toolbar__title-group">
            <div class="app-toolbar__eyebrow">SubHUB</div>
            <div class="app-toolbar__title">{{ $route.meta.title }}</div>
          </div>
        </div>

        <div class="app-toolbar__right">
          <q-btn-dropdown
            flat
            no-caps
            icon="account_circle"
            class="app-toolbar__account"
            content-class="app-toolbar__account-menu"
          >
            <template #label>
              <span class="app-toolbar__username">{{ userState.username }}</span>
            </template>

            <q-list dense style="min-width: 120px">
              <q-item clickable v-close-popup @click="logout">
                <q-item-section>退出登录</q-item-section>
              </q-item>
            </q-list>
          </q-btn-dropdown>
        </div>
      </q-toolbar>
    </q-header>

    <q-drawer v-model="leftDrawerOpen" class="app-drawer" :breakpoint="880" :width="304" show-if-above bordered>
      <div class="app-drawer__inner">
        <div class="app-brand">
          <div class="app-brand__logo-wrap">
            <img src="icons/logo.png" alt="" class="app-brand__logo" />
          </div>
          <div class="app-brand__copy">
            <div class="app-brand__name">SubHUB</div>
            <div class="app-brand__meta">
              <span>本地字幕服务</span>
            </div>
          </div>
        </div>

        <q-list class="app-drawer__menu">
          <menu-item v-for="route in menus" :menu-info="route" :key="`${route.name}${route.path}`" />
        </q-list>
      </div>
    </q-drawer>

    <q-page-container class="app-page-container">
      <router-view />
    </q-page-container>
  </q-layout>
</template>

<script setup>
import routes from 'src/router/routes';
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import MenuItem from 'layouts/MenuItem';
import { userState } from 'src/store/userState';
import { LocalStorage } from 'quasar';
import AccessApi from 'src/api/AccessApi';

const router = useRouter();

const leftDrawerOpen = ref(false);
const menus = routes.find((e) => e.path === '/').children;

const logout = () => {
  userState.username = '';
  userState.accessToken = undefined;
  LocalStorage.remove('token');
  AccessApi.logout();
  router.push('/access/login');
};
</script>

<style scoped lang="scss">
.app-layout {
  min-height: 100vh;
}

.app-header {
  background: transparent;
}

.app-toolbar {
  box-sizing: border-box;
  /* Quasar 的 .q-toolbar 自带 width: 100%，叠加左右 margin 会溢出父容器
     （q-header 为 position: fixed; left: <抽屉宽>; right: 0），
     导致工具栏右侧顶出屏幕并出现横向滚动条。改为 width: auto，让左右 margin 从可用宽度中扣除。 */
  width: auto;
  margin: var(--csf-gutter) var(--csf-gutter) 0;
  min-height: 72px;
  padding: var(--csf-space-2) var(--csf-space-3);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-lg);
  background: var(--csf-surface-soft);
  box-shadow: var(--csf-shadow-panel);
  backdrop-filter: blur(18px);
}

.app-toolbar__left,
.app-toolbar__right {
  display: flex;
  align-items: center;
}

.app-toolbar__left {
  gap: var(--csf-space-2);
  min-width: 0;
}

.app-toolbar__right {
  margin-left: auto;
  gap: var(--csf-space-2);
  min-width: 0;
}

.app-toolbar__menu {
  background: var(--csf-bg);
  color: var(--csf-text);
}

.app-toolbar__title-group {
  min-width: 0;
}

.app-toolbar__eyebrow {
  font-size: 11px;
  font-weight: 700;
  line-height: 1;
  text-transform: uppercase;
  color: var(--csf-text-subtle);
}

.app-toolbar__title {
  margin-top: 6px;
  font-size: 21px;
  font-weight: 700;
  line-height: 1.1;
  color: var(--csf-text);
}

.app-toolbar__account {
  min-height: 42px;
  padding: 0 var(--csf-space-1) 0 var(--csf-space-2);
  border-radius: var(--csf-radius-sm);
  background: var(--csf-bg);
  color: var(--csf-text);
}

.app-toolbar__username {
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}

.app-drawer {
  background: transparent;
}

.app-drawer__inner {
  display: flex;
  flex-direction: column;
  height: calc(100% - var(--csf-gutter) * 2);
  margin: var(--csf-gutter);
  padding: var(--csf-space-4);
  border: 1px solid var(--csf-border);
  border-radius: var(--csf-radius-lg);
  background: var(--csf-surface);
  box-shadow: var(--csf-shadow-elevated);
  backdrop-filter: blur(18px);
}

.app-brand {
  display: flex;
  align-items: center;
  gap: var(--csf-space-3);
  margin-top: var(--csf-space-2);
}

.app-brand__logo-wrap {
  display: grid;
  width: 52px;
  height: 52px;
  place-items: center;
  border-radius: var(--csf-radius-sm);
  background: var(--csf-bg-elevated);
  box-shadow: var(--csf-shadow-inset);
}

.app-brand__logo {
  width: 34px;
  height: 34px;
  object-fit: contain;
}

.app-brand__copy {
  min-width: 0;
}

.app-brand__name {
  font-size: 18px;
  font-weight: 700;
  color: var(--csf-text);
}

.app-brand__meta {
  display: flex;
  align-items: center;
  gap: var(--csf-space-2);
  margin-top: var(--csf-space-1);
  font-size: 12px;
  color: var(--csf-text-subtle);
}

.app-drawer__menu {
  flex: 1 1 auto;
  min-height: 0;
  margin-top: var(--csf-space-8);
  overflow-y: auto;
}

@media (max-width: 1023px) {
  .app-toolbar {
    margin: var(--csf-space-3) var(--csf-space-3) 0;
    min-height: 64px;
  }

  .app-toolbar__title {
    font-size: 18px;
  }

  .app-toolbar__right {
    gap: var(--csf-space-1);
  }
}

@media (max-width: 599px) {
  .app-toolbar {
    padding: var(--csf-space-2);
  }

  .app-toolbar__left {
    flex: 1 1 auto;
  }

  .app-toolbar__title-group {
    max-width: 148px;
  }

  .app-toolbar__eyebrow {
    font-size: 10px;
  }

  .app-toolbar__title {
    margin-top: var(--csf-space-1);
    font-size: 16px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .app-toolbar__account {
    padding: 0 var(--csf-space-1) 0 var(--csf-space-2);
  }

  .app-toolbar__username {
    display: none;
  }
}
</style>

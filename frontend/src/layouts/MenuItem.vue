<template>
  <div v-if="menuInfo.meta && menuInfo.meta.title" class="menu-block">
    <q-item :to="{ name: menuInfo.name }" :active="$route.name === menuInfo.name" clickable v-ripple class="menu-link">
      <q-item-section v-if="menuInfo.meta.icon" avatar class="menu-link__avatar">
        <q-icon :name="menuInfo.meta.icon" />
      </q-item-section>
      <q-item-section class="menu-link__label">{{ menuInfo.meta.title }}</q-item-section>
    </q-item>
  </div>
</template>

<script>
import { defineComponent } from 'vue';

export default defineComponent({
  name: 'MenuItem',
  props: {
    menuInfo: {
      type: Object,
      required: true,
    },
  },
});
</script>

<style scoped lang="scss">
.menu-block + .menu-block {
  margin-top: var(--csf-space-2);
}

.menu-link {
  min-height: 48px;
  border-radius: var(--csf-radius-sm);
  color: var(--csf-text-secondary);
  transition: background-color 0.2s ease, color 0.2s ease, transform 0.2s ease;
}

.menu-link:hover {
  background: var(--csf-bg);
  color: var(--csf-text);
}

.menu-link.q-router-link--active {
  background: var(--csf-primary-soft);
  color: var(--csf-primary);
}

.menu-link__avatar {
  min-width: 36px;
  color: inherit;
}

.menu-link__label {
  font-weight: 600;
}
</style>

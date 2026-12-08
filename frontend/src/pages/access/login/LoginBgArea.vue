<template>
  <div class="login-bg" aria-hidden="true">
    <div class="login-bg__timeline">
      <span></span>
      <span></span>
      <span></span>
      <span></span>
      <span></span>
    </div>
  </div>
</template>

<script setup></script>

<style scoped lang="scss">
.login-bg {
  position: fixed;
  inset: 0;
  overflow: hidden;
  background: linear-gradient(180deg, var(--csf-surface-strong) 0%, var(--csf-surface-muted) 100%);
  z-index: -1;
}

.login-bg::before,
.login-bg::after {
  content: '';
  position: absolute;
  inset: 0;
}

.login-bg::before {
  background: linear-gradient(180deg, var(--csf-primary-wash) 0%, transparent 32%),
    repeating-linear-gradient(
      90deg,
      transparent 0,
      transparent 104px,
      var(--csf-border-faint) 104px,
      var(--csf-border-faint) 105px
    );
}

.login-bg::after {
  background: linear-gradient(180deg, transparent 0%, var(--csf-surface-faint) 100%);
}

.login-bg__timeline {
  position: absolute;
  left: 12%;
  right: 12%;
  bottom: 12%;
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 14px;
}

.login-bg__timeline span {
  display: block;
  height: 10px;
  border-radius: 999px;
  background: linear-gradient(90deg, var(--csf-primary-soft), var(--csf-secondary-soft));
}

@media (max-width: 780px) {
  .login-bg__timeline {
    left: 8%;
    right: 8%;
  }
}
</style>

import { getCurrentInstance, onBeforeUnmount, ref } from 'vue';

const useInterval = (fn, ms, autoStart = true) => {
  const timer = ref(null);
  if (autoStart) {
    timer.value = setInterval(() => {
      fn();
    }, ms);
    fn();
  }
  const resetInterval = () => {
    clearInterval(timer.value);
    timer.value = setInterval(() => {
      fn();
    }, ms);
    fn();
  };
  const stopInterval = () => {
    clearInterval(timer.value);
  };
  // 模块顶层也会调用（如 use-settings.js），此时没有组件实例，注册卸载钩子只会报警告
  if (getCurrentInstance() !== null) {
    onBeforeUnmount(() => {
      clearInterval(timer.value);
    });
  }
  return {
    timer,
    resetInterval,
    stopInterval,
  };
};

export default useInterval;

<script setup lang="ts">
import { computed } from "vue";
const published = defineModel<string | null>({ required: true });
defineProps<{ disabled?: boolean }>();
// datetime-local 不含时区，编辑与前台展示统一使用北京时间。
const localTime = computed({
  get() {
    if (!published.value) return "";
    return new Date(Date.parse(published.value) + 8 * 3600000)
      .toISOString()
      .slice(0, 19);
  },
  set(value: string) {
    published.value = value ? new Date(value + "+08:00").toISOString() : null;
  },
});
</script>
<template>
  <label class="published-field">
    发布时间（北京时间）
    <input
      v-model="localTime"
      type="datetime-local"
      step="1"
      :disabled="disabled"
      aria-label="发布时间"
    />
    <small class="muted"
      >仅影响显示和排序。留空沿用原时间，首次发布时自动填写。</small
    >
  </label>
</template>
<style scoped>
.published-field {
  display: grid;
  gap: 6px;
  min-width: 0;
  font-size: 13px;
}
.published-field input {
  width: 100%;
  min-width: 0;
  font-size: 13px;
  padding-inline: 8px;
}
small {
  font-weight: 400;
}
</style>

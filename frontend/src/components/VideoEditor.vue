<script setup lang="ts">
import { ref, computed } from "vue";
import { parseBilibili, validVideo, type Video } from "../lib/bilibili";
import BilibiliPlayer from "./BilibiliPlayer.vue";
defineProps<{ title: string }>();
const video = defineModel<Video>({ required: true });
const preview = ref(false);
const valid = computed(() => validVideo(video.value));
function change(event: Event) {
  const raw = (event.target as HTMLInputElement).value.trim();
  const parsed = parseBilibili(raw);
  preview.value = false;
  video.value = {
    ...video.value,
    video_id: parsed?.id ?? raw,
    page: parsed && raw !== parsed.id ? parsed.page : video.value.page,
  };
}
</script>
<template>
  <section class="admin-panel video-settings">
    <div class="panel-heading">
      <h2>B 站视频</h2>
      <button
        type="button"
        class="btn secondary"
        :disabled="!valid"
        @click="preview = !preview"
      >
        {{ preview ? "收起预览" : "预览播放" }}
      </button>
    </div>
    <label
      >视频链接或 BV 号
      <input
        :value="video.video_id"
        placeholder="https://www.bilibili.com/video/BV…"
        @input="change"
        maxlength="2048"
        autocomplete="off"
      />
    </label>
    <p class="muted small-text" v-if="!video.video_id">
      粘贴 B 站完整视频链接，自动提取 BV 号和分 P。
    </p>
    <p v-else-if="!parseBilibili(video.video_id)" role="alert">
      无法识别，请使用 BV 号或 bilibili.com/video/ 完整链接。
    </p>
    <div class="video-options">
      <label
        >分 P<input
          v-model.number="video.page"
          type="number"
          min="1"
          max="10000"
      /></label>
      <label
        >时长（秒，0 表示不展示）<input
          v-model.number="video.duration"
          type="number"
          min="0"
      /></label>
      <label class="checkbox-label"
        ><input v-model="video.autoplay" type="checkbox" />自动播放</label
      >
      <label class="checkbox-label"
        ><input v-model="video.danmaku" type="checkbox" />默认显示弹幕</label
      >
    </div>
    <BilibiliPlayer v-if="preview && valid" :video="video" :title="title" />
  </section>
</template>
<style scoped>
.video-options {
  display: grid;
  gap: 14px;
  grid-template-columns: repeat(auto-fit, minmax(min(200px, 100%), 1fr));
  margin-top: 16px;
}
.video-settings [role="alert"] {
  color: var(--danger);
}
</style>

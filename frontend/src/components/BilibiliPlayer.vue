<script setup lang="ts">
import { computed } from "vue";
import { watchUrl, type Video } from "../lib/bilibili";
const props = defineProps<{ video: Video; title: string }>();
const source = computed(() => {
  const v = props.video;
  const params = new URLSearchParams({
    bvid: v.video_id,
    p: String(v.page),
    poster: "1",
    autoplay: v.autoplay ? "1" : "0",
    danmaku: v.danmaku ? "1" : "0",
  });
  return "https://player.bilibili.com/player.html?" + params;
});
</script>
<template>
  <section class="bili-player">
    <iframe
      :key="source"
      :src="source"
      :title="title || 'B 站视频预览'"
      loading="lazy"
      allow="autoplay; fullscreen; picture-in-picture"
      allowfullscreen
    ></iframe>
    <footer>
      <span>BILIBILI · P{{ video.page }}</span>
      <a
        class="text-link"
        :href="watchUrl(video)"
        target="_blank"
        rel="noopener noreferrer"
        >前往 B 站观看 ↗</a
      >
    </footer>
  </section>
</template>
<style scoped>
.bili-player {
  margin: 1.25rem 0;
  min-width: 0;
}
iframe {
  display: block;
  width: 100%;
  aspect-ratio: 16/9;
  border: 0;
  border-radius: var(--radius);
  background: #171513;
}
footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
  color: var(--muted);
  font-size: 13px;
}
footer span {
  font-family: ui-monospace, monospace;
}
</style>

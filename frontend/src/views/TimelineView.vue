<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import TimelineIntro from "../components/TimelineIntro.vue";
import TimelineOutro from "../components/TimelineOutro.vue";
import { api, errorMessage } from "../lib/api";
import type { TimelinePage } from "../lib/types";
const timeline = ref<TimelinePage>();
const entries = computed(() => timeline.value?.entries);
const error = ref("");
const pictures = computed(() => {
  const fallback =
    entries.value
      ?.flatMap((entry) => [entry.first, entry.second])
      .filter(Boolean) ?? [];
  return [
    timeline.value?.ribbonFirst || fallback[0] || "/avatar.jpg",
    timeline.value?.ribbonSecond || fallback[1] || "/timeline/kite.svg",
  ];
});
async function load() {
  error.value = "";
  try {
    timeline.value = await api<TimelinePage>("/timeline");
  } catch (e) {
    error.value = errorMessage(e);
  }
}
onMounted(load);
</script>
<template>
  <TimelineIntro
    :images="pictures"
    :title-first="timeline?.titleFirst"
    :title-second="timeline?.titleSecond"
    :scroll-hint="timeline?.scrollHint"
    :heading="timeline?.heading"
    :description="timeline?.description"
  />
  <div v-if="error" class="error-panel" role="alert">
    {{ error }} <button class="text-link" @click="load">重试</button>
  </div>
  <p v-else-if="!entries" class="loading-panel">正在读取时间线…</p>
  <p v-else-if="!entries.length" class="loading-panel">还没有留下记录。</p>
  <ol v-else aria-label="时间线">
    <li
      v-for="(entry, index) in entries"
      :key="index"
      :class="{ reverse: index % 2, plain: !entry.first && !entry.second }"
    >
      <div class="story">
        <h2>{{ entry.period }}</h2>
        <h3>{{ entry.title }}</h3>
        <p>{{ entry.body }}</p>
      </div>
      <div v-if="entry.first || entry.second" class="photos">
        <img
          v-for="(url, n) in [entry.first, entry.second].filter(Boolean)"
          :key="n"
          :src="url"
          :alt="entry.title + ' · ' + (n + 1)"
          loading="lazy"
        />
      </div>
      <svg
        v-if="index + 1 < entries.length"
        aria-hidden="true"
        class="trail"
        viewBox="0 0 1000 200"
        preserveAspectRatio="none"
      >
        <path
          d="M780 0 C740 270 545 -20 425 100 C365 160 263 80 263 193"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-dasharray="7 10"
          stroke-linecap="round"
          vector-effect="non-scaling-stroke"
        />
        <path
          d="M246 174l17 19 18-19"
          fill="none"
          stroke="currentColor"
          stroke-width="3"
        />
      </svg>
      <div v-else class="continued">
        <svg aria-hidden="true" viewBox="0 0 90 64" width="90" height="64">
          <path
            d="M76 2 C76 30 25 18 42 60"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-dasharray="5 8"
            stroke-linecap="round"
          />
        </svg>
        <strong>未完待续<span class="heading-dot">.</span></strong>
      </div>
    </li>
  </ol>
  <TimelineOutro v-if="entries?.length" />
</template>
<style scoped>
ol {
  margin: 0;
  padding: 10svh 0 0;
  list-style: none;
}
li {
  display: grid;
  grid-template-columns: 40% 55%;
  justify-content: space-between;
  align-items: center;
}
.reverse {
  grid-template-columns: 55% 40%;
}
.reverse .photos {
  grid-area: 1/1;
}
.reverse .story {
  grid-column: 2;
}
.story {
  text-align: center;
  overflow-wrap: anywhere;
  padding: 20px 0;
}
.plain .story {
  grid-column: 1/-1;
  max-width: 640px;
  justify-self: center;
}
h2 {
  font:
    400 clamp(38px, 5.25vw, 78px)/1.2 Anton,
    sans-serif;
  margin: 0;
}
h3 {
  margin: 22px 0 10px;
  font-size: clamp(20px, 2vw, 28px);
}
p {
  white-space: pre-wrap;
  line-height: 1.95;
  color: var(--muted);
  margin: 0;
}
.photos {
  position: relative;
  aspect-ratio: 1.58;
}
.photos img {
  position: absolute;
  top: 7%;
  left: 4%;
  width: 55%;
  height: 80%;
  object-fit: cover;
  background: #fffdf7;
  padding: 2% 2% 6%;
  transform: rotate(-13deg);
  box-shadow:
    0 6px 18px #33160028,
    0 1px 3px #33160024;
}
.photos img + img {
  transform: rotate(7deg);
  width: 47%;
  height: 88%;
  left: 50%;
  top: 10%;
}
.reverse img:first-child {
  transform: rotate(-5deg);
  top: 0;
}
.reverse img + img {
  top: 27%;
  left: 46%;
  height: 74%;
  transform: rotate(4deg);
}
.photos img:only-child {
  left: 18%;
  width: 65%;
  height: 90%;
  transform: rotate(-5deg);
}
.trail {
  width: 100%;
  height: clamp(108px, 17vw, 210px);
  grid-column: 1/-1;
  margin: 20px 0;
}
.reverse .trail {
  transform: scaleX(-1);
}
.continued {
  grid-column: 2;
  justify-self: center;
  display: grid;
  justify-items: center;
  gap: 10px;
  margin-top: 30px;
  font-size: clamp(21px, 2vw, 30px);
  letter-spacing: 0.09em;
}
.reverse .continued {
  grid-column: 1;
}
.plain .continued {
  grid-column: 1/-1;
  margin-top: 0;
}
.reverse .continued svg {
  transform: scaleX(-1);
}
@media (max-width: 700px) {
  li,
  .reverse {
    display: flex;
    flex-direction: column;
  }
  .story {
    width: 100%;
    padding: 0 0 32px;
  }
  .photos {
    width: 94%;
  }
  h2 {
    font-size: 12vw;
  }
  h3 {
    margin-top: 14px;
  }
  .trail {
    height: 88px;
  }
}
</style>

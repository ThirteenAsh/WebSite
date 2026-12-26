<script setup lang="ts">
import { useRouter } from "vue-router";
import { computed, ref } from "vue";
import { watchUrl, durationText } from "../lib/bilibili";
import { useProjectCard } from "../lib/traffic";
import type { Content } from "../lib/types";
import {
  contentPath,
  formatDate,
  repoDisplay,
  splitLineTags,
} from "../lib/types";
import { markdownExcerpt } from "../lib/markdown";
import Icon from "./Icon.vue";
import LikeButton from "./LikeButton.vue";
import Gallery from "./Gallery.vue";
import MomentCard from "./MomentCard.vue";
const props = defineProps<{
  content: Content;
  index?: number;
  homePreview?: boolean;
}>();
const router = useRouter();
function openCard(event: MouseEvent) {
  if (
    event.defaultPrevented ||
    event.button > 1 ||
    event.altKey ||
    (event.target instanceof Element &&
      event.target.closest(
        "a,button,input,textarea,select,dialog,[role=button]",
      ))
  )
    return;
  const selection = window.getSelection();
  if (
    selection &&
    !selection.isCollapsed &&
    selection.containsNode(event.currentTarget as Node, true)
  )
    return;
  const path = contentPath(props.content);
  if (event.button === 1 || event.ctrlKey || event.metaKey || event.shiftKey) {
    window.open(router.resolve(path).href, "_blank", "noopener");
  } else {
    void router.push(path);
  }
}
const repo = computed(() => repoDisplay(props.content));
const card = ref<HTMLElement>();
const track = useProjectCard(card, () => props.content);
const labels = computed(() => splitLineTags(props.content.label));
const projectLabels = computed(() => {
  if (labels.value.length) return labels.value;
  if (props.content.video) return [];
  const languages = splitLineTags(repo.value.language);
  return languages.length ? languages : ["独立项目"];
});
const bodyPreview = computed(
  () =>
    markdownExcerpt(props.content.body_preview || "", 600) ||
    props.content.summary ||
    "打开这篇文章，继续阅读。",
);
</script>
<template>
  <article
    v-if="content.kind === 'project'"
    ref="card"
    @click="openCard"
    @auxclick="openCard"
    class="project-card paper-card"
    :class="{ 'video-card': content.video }"
  >
    <aside v-if="!content.video" class="project-date">
      <strong>项目 {{ String((index ?? 0) + 1).padStart(2, "0") }}</strong>
      <span>{{ repo.updated_at ? "仓库更新" : "发布于" }}</span>
      <time :datetime="repo.updated_at || content.published_at || undefined">{{
        formatDate(repo.updated_at || content.published_at)
      }}</time>
      <span class="project-category">{{ projectLabels.join(" · ") }}</span>
    </aside>
    <div class="project-main">
      <div class="project-card-top">
        <strong v-if="content.video" class="video-heading">视频</strong>
        <span
          v-for="(label, i) in projectLabels"
          :key="label"
          class="badge content-tag"
          :class="`tag-tone-${i % 5}`"
          >{{ label }}</span
        >
        <time
          v-if="content.video && content.published_at"
          :datetime="content.published_at"
          >{{ formatDate(content.published_at) }}</time
        >
      </div>
      <RouterLink
        v-if="content.video"
        :to="contentPath(content)"
        class="video-cover"
        :aria-label="'播放 ' + content.title"
      >
        <img
          v-if="content.cover_url"
          :src="content.cover_url"
          loading="lazy"
          alt=""
        />
        <span aria-hidden="true">▶</span>
        <small v-if="content.video.duration">{{
          durationText(content.video.duration)
        }}</small>
      </RouterLink>
      <RouterLink :to="contentPath(content)" class="card-title"
        ><h3>{{ content.title }}</h3></RouterLink
      >
      <p class="project-description">
        {{ content.summary || repo.description || "这个想法正在生长。" }}
      </p>
      <div class="project-card-bottom">
        <div v-if="!content.video" class="tech-tags">
          <span v-for="tag in content.tech_stack" :key="tag">{{ tag }}</span>
        </div>
        <div class="project-card-actions">
          <a
            v-if="content.video"
            class="project-pill"
            target="_blank"
            rel="noopener noreferrer"
            :href="watchUrl(content.video)"
            >B 站观看 ↗</a
          >
          <a
            v-else-if="repo.url"
            :href="repo.url"
            @click="track('github')"
            @auxclick.middle="track('github')"
            target="_blank"
            rel="noopener noreferrer"
            class="project-pill repository-link"
            >GitHub 仓库</a
          >
          <RouterLink :to="contentPath(content)" class="project-pill">{{
            content.video ? "观看作品" : "项目详情"
          }}</RouterLink>
        </div>
      </div>
      <div
        v-if="content.release_url || content.docs_url || content.demo_url"
        class="project-extra-links"
      >
        <a
          v-if="content.release_url"
          :href="content.release_url"
          @click="track('downloads')"
          @auxclick.middle="track('downloads')"
          target="_blank"
          rel="noopener noreferrer"
          class="project-pill"
          >版本与下载</a
        >
        <a
          v-if="content.docs_url"
          :href="content.docs_url"
          target="_blank"
          rel="noopener noreferrer"
          class="project-pill"
          >项目文档</a
        >
        <a
          v-if="content.demo_url"
          :href="content.demo_url"
          @click="track('demo')"
          @auxclick.middle="track('demo')"
          target="_blank"
          rel="noopener noreferrer"
          class="project-pill"
          >在线体验</a
        >
      </div>
    </div>
  </article>
  <MomentCard v-else-if="content.kind === 'moment'" :content="content" />
  <article
    v-else
    class="writing-card paper-card"
    @click="openCard"
    @auxclick="openCard"
  >
    <div class="writing-date">
      <time :datetime="content.published_at || undefined">{{
        formatDate(content.published_at)
      }}</time
      ><span
        v-for="(label, i) in labels.length ? labels : ['内容分享']"
        :key="label"
        class="type-dot content-tag"
        :class="`tag-tone-${i % 5}`"
        >{{ label }}</span
      >
    </div>
    <div class="writing-main">
      <RouterLink
        v-if="content.title"
        :to="contentPath(content)"
        class="card-title"
        ><h3>{{ content.title }}</h3></RouterLink
      >
      <p
        class="writing-summary"
        :class="{ 'writing-body-preview': homePreview }"
      >
        {{
          homePreview
            ? bodyPreview
            : content.summary || "打开这篇文章，继续阅读。"
        }}
      </p>
      <RouterLink
        v-if="content.cover_url"
        :to="contentPath(content)"
        class="writing-cover"
        ><img :src="content.cover_url" :alt="content.title" loading="lazy"
      /></RouterLink>
      <Gallery :images="content.images" />
      <div class="writing-bottom">
        <div class="content-stats">
          <span><Icon name="eye" :size="16" />{{ content.view_count }}</span
          ><LikeButton :content="content" />
        </div>
        <RouterLink :to="contentPath(content)" class="text-link"
          >继续阅读<Icon name="right" :size="16"
        /></RouterLink>
      </div>
    </div>
  </article>
</template>

<style scoped>
.project-card,
.writing-card {
  cursor: pointer;
}
.project-card.video-card {
  display: block;
  padding: clamp(16px, 2vw, 24px);
  container-type: inline-size;
}
.video-card .project-main {
  display: grid;
  grid-template-columns: minmax(0, 32%) minmax(0, 1fr);
  column-gap: clamp(18px, 3cqw, 32px);
  align-content: center;
}
.video-card .project-card-top {
  margin-bottom: 8px;
  gap: 9px;
}
.video-heading {
  font-size: 20px;
  line-height: 1.4;
  margin-right: 4px;
}
.video-card time {
  margin-left: auto;
  font:
    12px ui-monospace,
    monospace;
  color: var(--muted);
}
.video-card .video-cover {
  grid-column: 1;
  grid-row: 1/5;
  align-self: center;
  width: 100%;
  margin: 0;
}
.video-card .card-title h3 {
  font-size: clamp(18px, 2.2cqw, 22px);
  line-height: 1.45;
}
.video-card .project-description {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  margin: 6px 0 14px;
  font-size: 14px;
  line-height: 1.7;
}
.video-card .project-card-bottom {
  padding-top: 12px;
  align-self: end;
}
.video-card .project-card-actions {
  flex-shrink: 1;
}
@container (max-width: 620px) {
  .video-card .project-main {
    grid-template-columns: minmax(0, 1fr);
  }
  .video-card .video-cover {
    grid-row: 2;
    margin: 4px 0 12px;
  }
  .video-card .project-card-bottom {
    align-items: flex-start;
  }
  .video-heading {
    font-size: 18px;
  }
}

.video-cover {
  position: relative;
  display: grid;
  place-items: center;
  aspect-ratio: 16/9;
  overflow: hidden;
  background: repeating-linear-gradient(
    -45deg,
    var(--chip) 0 16px,
    var(--paper) 16px 32px
  );
  border: 1.5px solid var(--ink);
  border-radius: 12px;
  margin-bottom: 16px;
}
.video-cover img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.video-cover span {
  display: grid;
  place-items: center;
  position: relative;
  width: clamp(38px, 5cqw, 50px);
  aspect-ratio: 1;
  border-radius: 50%;
  background: var(--yellow);
  border: 2px solid #29221d;
  color: #29221d;
  box-shadow: 3px 3px #29221d;
  font-size: 18px;
  text-indent: 3px;
}
.video-cover:hover span {
  background: var(--accent);
}
.video-cover small {
  position: absolute;
  right: 10px;
  bottom: 10px;
  background: #000c;
  color: white;
  padding: 4px 8px;
  border-radius: 5px;
  font: 13px monospace;
}
</style>

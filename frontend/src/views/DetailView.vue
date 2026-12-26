<script setup lang="ts">
import { defineAsyncComponent, computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api, ApiError, errorMessage, ensureVisitor, notify } from "../lib/api";
import {
  contentPath,
  publicKey,
  formatDate,
  splitLineTags,
  type Content,
} from "../lib/types";
import Icon from "../components/Icon.vue";
import MarkdownBody from "../components/MarkdownBody.vue";
import Gallery from "../components/Gallery.vue";
import LikeButton from "../components/LikeButton.vue";
import BilibiliPlayer from "../components/BilibiliPlayer.vue";
import RepoPanel from "../components/RepoPanel.vue";
import { measurePage } from "../lib/traffic";
import MomentCard from "../components/MomentCard.vue";
const route = useRoute(),
  router = useRouter(),
  content = ref<Content>(),
  loading = ref(true),
  error = ref(""),
  missing = ref(false);
const isProject = computed(() => content.value?.kind === "project");
const labels = computed(() => splitLineTags(content.value?.label));
const ArticleBody = defineAsyncComponent(
  () => import("../components/ArticleBody.vue"),
);
const readingBody = ref<HTMLElement>();
let visit: ReturnType<typeof measurePage> | undefined;
watch(
  [content, loading],
  ([item, busy], _, cleanup) => {
    if (!item || busy) return;
    visit = measurePage(item.kind, item.id, readingBody.value);
    cleanup(visit.stop);
  },
  { flush: "post" },
);
let request = 0;
async function load() {
  const id = ++request;
  loading.value = true;
  error.value = "";
  missing.value = false;
  content.value = undefined;
  try {
    await ensureVisitor();
    const c = await api<Content>(
      `/contents/${encodeURIComponent(String(route.params.id))}`,
    );
    if (id !== request) return;
    if (route.path !== contentPath(c)) {
      await router.replace(contentPath(c));
      return;
    }
    content.value = c;
    document.title = `${c.kind === "moment" ? "日常" : c.title} · ThirteenAsh`;
    try {
      const stat = await api<{ view_count: number }>(
        `/contents/${publicKey(c)}/view`,
        {
          method: "POST",
        },
      );
      if (id === request && content.value)
        content.value.view_count = stat.view_count;
    } catch {
      /* 统计失败不影响阅读 */
    }
  } catch (e) {
    if (id === request) {
      error.value = errorMessage(e);
      missing.value = e instanceof ApiError && e.status === 404;
    }
  } finally {
    if (id === request) loading.value = false;
  }
}
watch(() => route.path, load, { immediate: true });
function goBack() {
  if (window.history.state?.back) {
    router.back();
    return;
  }
  // 分享链接或新标签页没有站内历史，避免返回到空白页。
  void router.replace(isProject.value ? "/projects" : "/articles");
}
async function share() {
  try {
    await navigator.clipboard.writeText(location.href);
    notify("链接已复制");
  } catch {
    notify("请复制浏览器地址栏中的链接", "error");
  }
}
</script>
<template>
  <div v-if="loading" class="loading-panel" role="status">
    正在打开这篇记录…
  </div>
  <div v-else-if="error" class="empty-panel" role="alert">
    <h1>{{ missing ? "这篇记录暂时不在这里。" : "暂时无法打开" }}</h1>
    <p>{{ error }}</p>
    <RouterLink to="/" class="btn secondary">回到首页</RouterLink
    ><button v-if="!missing" class="btn secondary" @click="load">重试</button>
  </div>
  <section v-else-if="content?.kind === 'moment'" class="moment-detail">
    <RouterLink to="/moments" class="text-link"
      ><Icon name="back" :size="17" />全部日常</RouterLink
    >
    <MomentCard :content="content" :count-view="false" />
    <button class="text-link moment-share" @click="share">
      <Icon name="link" :size="16" />复制链接
    </button>
  </section>
  <article
    v-else-if="content"
    class="detail-page"
    :class="{ 'notebook-page': !isProject }"
  >
    <div class="detail-navigation">
      <div v-if="!isProject" id="article-navigation"></div>
      <button type="button" class="text-link detail-back" @click="goBack">
        <Icon name="back" :size="17" />返回上一页
      </button>
    </div>
    <header class="detail-header">
      <p class="eyebrow">
        {{
          content.video
            ? "BILIBILI / VIDEO"
            : isProject
              ? "PROJECT NOTES"
              : "WORDS & THOUGHTS"
        }}
      </p>
      <h1>{{ content.title }}</h1>
      <div class="detail-meta">
        <span
          v-for="(label, i) in labels.length
            ? labels
            : [content.video ? '视频作品' : isProject ? '独立项目' : '文章']"
          :key="label"
          class="badge content-tag"
          :class="`tag-tone-${i % 5}`"
          >{{ label }}</span
        >
        ThirteenAsh <time>{{ formatDate(content.published_at) }}</time
        ><span
          ><Icon name="eye" :size="16" />{{ content.view_count }} 次浏览</span
        >
      </div>
      <p v-if="content.summary" class="detail-summary">{{ content.summary }}</p>
    </header>
    <BilibiliPlayer
      v-if="content.video"
      :video="content.video"
      :title="content.title"
    />
    <RepoPanel
      v-else-if="isProject"
      :content="content"
      @action="visit?.act($event)"
    />
    <img
      v-if="content.cover_url && !content.video"
      class="detail-cover"
      :src="content.cover_url"
      :alt="content.title"
    />
    <div class="detail-body" :class="{ 'paper-card': isProject }">
      <div ref="readingBody">
        <ArticleBody
          v-if="content.kind === 'article'"
          :source="content.body"
          :preview-theme="content.preview_theme"
          :code-theme="content.code_theme"
        />
        <MarkdownBody v-else :source="content.body" />
        <p
          v-if="!content.video && !content.body && !content.images.length"
          class="muted"
        >
          更多内容，慢慢补上。
        </p>
        <Gallery :images="content.images" />
      </div>
      <div v-if="content.tech_stack.length" class="tech-tags detail-tech">
        <span v-for="tag in content.tech_stack" :key="tag">{{ tag }}</span>
      </div>
      <div class="detail-end">
        <span>{{ content.video ? "感谢观看。" : "谢谢你读到这里。" }}</span>
        <div>
          <LikeButton :content="content" @liked="visit?.act('liked')" /><button
            class="text-link"
            @click="share"
          >
            <Icon name="link" :size="16" />复制链接
          </button>
        </div>
      </div>
    </div>
  </article>
</template>
<style scoped>
.detail-navigation,
#article-navigation {
  display: contents;
}
@media (width < 1160px) {
  .notebook-page .detail-navigation {
    display: flex;
    align-items: center;
    gap: 24px;
    margin-bottom: 28px;
  }
  .notebook-page .detail-navigation:has(#article-navigation:not(:empty)) {
    position: sticky;
    top: 0;
    z-index: 10;
    min-height: 46px;
    padding-top: env(safe-area-inset-top);
    background: var(--paper);
    border-bottom: 1px solid var(--line);
  }
  .notebook-page .detail-back {
    margin-bottom: 0;
  }
}
.moment-detail {
  max-width: 700px;
  margin: 25px auto 70px;
}
.moment-share {
  margin: 18px 0 0 57px;
  color: var(--muted);
  font-size: 12px;
}
@media (max-width: 480px) {
  .moment-share {
    margin-left: 47px;
  }
}
</style>

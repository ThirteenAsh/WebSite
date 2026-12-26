<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api, site, errorMessage } from "../lib/api";
import {
  projectFilters as filters,
  projectFilter,
  type Content,
  type Page,
} from "../lib/types";
import Icon from "../components/Icon.vue";
import ContentCard from "../components/ContentCard.vue";
import Pagination from "../components/Pagination.vue";
import ArchiveCalendar from "../components/ArchiveCalendar.vue";
const props = defineProps<{ mode: "projects" | "articles" | "search" }>();
const route = useRoute(),
  router = useRouter(),
  input = ref(""),
  loading = ref(false),
  error = ref("");
const result = ref<Page<Content>>({ items: [], total: 0, page: 1, pages: 0 });
const q = computed(() =>
  typeof route.query.q === "string" ? route.query.q.trim() : "",
);
const title = computed(
  () =>
    ({
      projects: "我的作品",
      articles: "这里有一些分享",
      search: "想找些什么呢？",
    })[props.mode],
);
const archiveCount = computed(() => {
  if (props.mode === "search") return null;
  if (!q.value && !selected.value && !loading.value && !error.value)
    return result.value.total;
  if (!site.settings || site.error) return null;
  return props.mode === "projects"
    ? site.counts.projects
    : (site.counts.articles ?? null);
});
const selected = computed(() =>
  props.mode === "projects" ? projectFilter(route.query.type) : "",
);
// 分类请求完成后再一起更新标题和列表，避免加载期间折叠页面。
const displayedType = ref<string>();
const switching = ref(false);
let request = 0;
async function load() {
  const id = ++request;
  input.value = q.value;
  error.value = "";
  if (props.mode === "search" && !q.value) {
    result.value = { items: [], total: 0, page: 1, pages: 0 };
    loading.value = false;
    return;
  }
  switching.value =
    props.mode === "projects" &&
    displayedType.value !== undefined &&
    (switching.value || displayedType.value !== selected.value);
  loading.value = true;
  const params = new URLSearchParams({
    page: String(Number(route.query.page) || 1),
    limit: "12",
  });
  if (props.mode === "projects") params.set("kind", "project");
  if (selected.value) params.set("project_type", selected.value);
  if (props.mode === "articles") params.set("kind", "article");
  if (q.value) params.set("q", q.value);
  try {
    const data = await api<Page<Content>>(`/contents?${params}`);
    if (id === request) {
      result.value = data;
      displayedType.value = selected.value;
    }
  } catch (e) {
    if (id === request) error.value = errorMessage(e);
  } finally {
    if (id === request) {
      loading.value = false;
      switching.value = false;
    }
  }
}
watch(
  () => [props.mode, selected.value, route.query.q, route.query.page],
  load,
  {
    immediate: true,
  },
);
function search() {
  router.push({
    path: route.path,
    query: {
      q: input.value.trim() || undefined,
      type: selected.value || undefined,
    },
  });
}
function page(n: number) {
  router.push({ path: route.path, query: { ...route.query, page: n } });
}
</script>
<template>
  <section
    class="listing-header"
    :class="{ 'listing-header--archive': mode !== 'search' }"
  >
    <div class="listing-intro">
      <p class="eyebrow">
        {{
          mode === "projects"
            ? "THE PROJECT ARCHIVE"
            : mode === "articles"
              ? "WORDS & THOUGHTS"
              : "SEARCH THE SPACE"
        }}
      </p>
      <h1>{{ title }}</h1>
      <p class="listing-description">
        {{
          mode === "projects"
            ? "写过的软件，拍过的视频。"
            : mode === "articles"
              ? "仅供参考"
              : "在作品、技术笔记和日常记录中搜索。"
        }}
      </p>
    </div>
    <ArchiveCalendar
      v-if="mode !== 'search'"
      :kind="mode"
      :count="archiveCount"
    />
    <form class="search-form" @submit.prevent="search">
      <Icon name="search" /><input
        v-model="input"
        :aria-label="mode === 'search' ? '搜索全部内容' : '搜索当前栏目'"
        maxlength="100"
        :placeholder="
          mode === 'search'
            ? '输入关键词，搜索所有内容…'
            : '输入关键词，搜索这个栏目…'
        "
      /><button class="btn primary" type="submit">搜索</button>
    </form>
  </section>
  <nav v-if="mode === 'projects'" aria-label="作品类型" class="project-filters">
    <RouterLink
      v-for="[type, label] in filters"
      :key="type"
      class="project-pill"
      :aria-current="selected === type ? 'page' : undefined"
      :to="{
        path: route.path,
        query: { q: q || undefined, type: type || undefined },
      }"
      >{{ label }}</RouterLink
    >
  </nav>
  <div v-if="loading && !switching" class="loading-panel" role="status">
    正在寻找…
  </div>
  <div v-else-if="error" class="error-panel" role="alert">
    {{ error }} <button class="text-link" @click="load">重试</button>
  </div>
  <div
    v-else-if="mode !== 'search' || q"
    :key="displayedType"
    :aria-busy="loading"
    :inert="loading"
    :class="{ 'project-results': mode === 'projects' }"
  >
    <div class="results-heading">
      <span>{{
        q
          ? `“${q}” 的搜索结果`
          : mode === "projects"
            ? (filters.find((f) => f[0] === displayedType)?.[1] ?? "所有作品")
            : "所有记录"
      }}</span
      ><span
        >{{ result.total }}
        {{ mode === "projects" ? "个作品" : "条内容" }}</span
      >
    </div>
    <div
      v-if="result.items.length"
      :class="mode === 'projects' ? 'project-grid' : 'writing-list'"
      class="results-list"
    >
      <ContentCard
        v-for="(c, i) in result.items"
        :key="c.id"
        :content="c"
        :index="(result.page - 1) * 12 + i"
      />
    </div>
    <div v-else class="empty-panel">
      <Icon :name="q ? 'search' : 'book'" :size="30" />
      <h3>{{ q ? "暂时没有找到相关内容。" : "新的记录，慢慢写。" }}</h3>
      <p>{{ q ? "试试更简短的关键词。" : "这里会陆续留下新的想法。" }}</p>
      <RouterLink v-if="q" :to="route.path" class="text-link"
        >清除搜索</RouterLink
      >
    </div>
    <Pagination :page="result.page" :pages="result.pages" @change="page" />
  </div>
  <div v-else class="empty-panel search-empty">
    <Icon name="search" :size="36" />
    <p>输入一个关键词，开始寻找。</p>
  </div>
</template>

<style scoped>
@media (min-width: 901px) {
  .project-grid :deep(.project-card:not(.video-card)) {
    padding: 22px 26px;
    grid-template-columns: 120px minmax(0, 1fr);
    gap: 24px;
  }
  .project-grid :deep(.project-description) {
    margin: 7px 0 14px;
    font-size: 15px;
    line-height: 1.75;
  }
}
/* 分类只有一张卡片时也给视口留足空间，防止浏览器自动向上修正滚动位置。 */
.project-results {
  min-height: calc(100dvh - 80px);
}
@media (prefers-reduced-motion: no-preference) {
  .project-results {
    animation: project-arrive 0.28s ease-out both;
  }
  @keyframes project-arrive {
    from {
      opacity: 0;
      transform: translateY(8px);
    }
  }
}

.project-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 20px 0;
}
.project-filters [aria-current="page"] {
  background: var(--ink);
  color: var(--paper);
}
</style>

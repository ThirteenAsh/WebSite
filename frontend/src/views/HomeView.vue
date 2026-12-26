<script setup lang="ts">
import { onMounted, ref } from "vue";
import { api, site, errorMessage } from "../lib/api";
import type { Content, Page } from "../lib/types";
import Icon from "../components/Icon.vue";
import ContentCard from "../components/ContentCard.vue";
import HomeIntro from "../components/HomeIntro.vue";
import ProfileLetter from "../components/ProfileLetter.vue";
import ProfileLetterTrigger from "../components/ProfileLetterTrigger.vue";
import InfiniteLoader from "../components/InfiniteLoader.vue";
import { useInfiniteFeed } from "../lib/infiniteFeed";
const letter = ref<InstanceType<typeof ProfileLetter>>();
const {
  items: writings,
  error: writingError,
  loadingMore,
  moreError,
  hasMore,
  reset: loadWritings,
  loadMore,
} = useInfiniteFeed("/contents?kind=writing&limit=5&preview=1");
const sections = ref([
  {
    type: "software",
    id: "featured-title",
    caption: "01 / THINGS I BUILD",
    title: "我的一些作品",
    link: "全部作品",
    empty: "这里会放上值得分享的作品。",
    items: [] as Content[],
  },
  {
    type: "video",
    id: "videos-title",
    caption: "02 / VIDEOS I MAKE",
    title: "我的一些视频",
    link: "全部视频",
    empty: "这里会放上精选视频。",
    items: [] as Content[],
  },
]);
const loading = ref(true),
  error = ref("");
async function load() {
  loading.value = true;
  error.value = "";
  try {
    await Promise.all([
      ...sections.value.map(async (section) => {
        const data = await api<Page<Content>>(
          `/contents?kind=project&project_type=${section.type}&featured=1&limit=4`,
        );
        section.items = data.items;
      }),
      loadWritings(),
    ]);
  } catch (e) {
    error.value = errorMessage(e);
  } finally {
    loading.value = false;
  }
}
async function retryHome() {
  await Promise.allSettled([site.load(), load()]);
}
onMounted(load);
</script>
<template>
  <ProfileLetter v-if="site.settings" ref="letter" :settings="site.settings" />
  <HomeIntro @retry="retryHome" v-slot="{ profileReady }">
    <ProfileLetterTrigger
      class="intro-letter"
      :disabled="!profileReady"
      @click="letter?.open()"
    />
  </HomeIntro>
  <section class="about-section" aria-labelledby="about-title">
    <div class="about-divider">
      <div class="about-avatar">
        <img
          :src="site.settings?.avatar_url || '/avatar.jpg'"
          :alt="`${site.settings?.name || 'ThirteenAsh'} 的头像`"
          width="96"
          height="96"
        />
      </div>
    </div>
    <div class="about-copy">
      <p class="eyebrow">A LITTLE ABOUT ME</p>
      <div class="about-heading">
        <h2 id="about-title">
          你好，我是 {{ site.settings?.name || "ThirteenAsh"
          }}<span class="heading-dot">.</span>
        </h2>
      </div>
      <p v-if="site.settings?.about" class="about-description">
        {{ site.settings.about }}
      </p>
      <div v-if="site.settings?.skills.length" class="about-skills">
        <span v-for="skill in site.settings.skills" :key="skill">{{
          skill
        }}</span>
      </div>
      <div class="about-actions">
        <ProfileLetterTrigger v-if="site.settings" @click="letter?.open()" />
        <RouterLink to="/timeline" class="timeline-link">
          <span>时间线</span>
          <svg aria-hidden="true" width="26" height="26" viewBox="0 0 32 32">
            <g
              transform="rotate(12 16 16)"
              stroke="#4b459f"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M13 3h6v6h-6z" fill="#fba5ac" />
              <path d="M12 3h8M24 10l2-2" />
              <circle cx="16" cy="18" r="11.5" fill="#b2a1ff" />
              <circle
                cx="16"
                cy="18"
                r="8.5"
                fill="#fff4cf"
                stroke-width="1.2"
              />
              <path d="M16 12v6l4 2" fill="none" />
              <circle cx="16" cy="18" r="1.4" fill="#ff6746" stroke="none" />
            </g>
            <path
              d="M6 1l1.5 4.5L12 7 7.5 8.5 6 13 4.5 8.5 0 7l4.5-1.5Z"
              fill="#ffda57"
              stroke="#ef8139"
            />
          </svg>
        </RouterLink>
        <a
          v-if="site.settings?.github_url"
          :href="site.settings.github_url"
          target="_blank"
          rel="noopener noreferrer"
          class="text-link"
          ><Icon name="github" :size="17" />在 GitHub 看更多<Icon
            name="arrow"
            :size="15"
          />
        </a>
      </div>
    </div>
  </section>
  <div v-if="error" class="error-panel" role="alert">
    {{ error }} <button class="text-link" @click="load">重试</button>
  </div>
  <section
    v-for="section in sections"
    :key="section.type"
    class="home-section"
    :aria-labelledby="section.id"
  >
    <div class="section-heading">
      <div>
        <p class="eyebrow">{{ section.caption }}</p>
        <h2 :id="section.id">
          {{ section.title }}<span class="heading-dot">.</span>
        </h2>
      </div>
      <RouterLink
        :to="{ path: '/projects', query: { type: section.type } }"
        class="text-link"
        >{{ section.link }}<Icon name="right" :size="17"
      /></RouterLink>
    </div>
    <div v-if="loading" class="loading-panel" role="status">
      正在翻开创作档案…
    </div>
    <div
      v-else-if="section.items.length"
      class="project-grid"
      :class="
        section.type === 'video' ? 'home-video-grid' : 'home-project-grid'
      "
    >
      <ContentCard
        v-for="(c, i) in section.items"
        :key="c.id"
        :content="c"
        :index="i"
      />
    </div>
    <div v-else class="empty-panel">
      <Icon name="code" :size="27" />
      <p>{{ section.empty }}</p>
      <RouterLink
        :to="{ path: '/projects', query: { type: section.type } }"
        class="text-link"
        >看看{{ section.link }} →</RouterLink
      >
    </div>
  </section>
  <section class="home-section" aria-labelledby="writing-title">
    <div class="section-heading">
      <div>
        <p class="eyebrow">03 / NOTES ALONG THE WAY</p>
        <h2 id="writing-title">最近...<span class="heading-dot">.</span></h2>
        <p class="section-description">内容分享和日常，偶尔会更新的！</p>
      </div>
      <div class="home-writing-links">
        <RouterLink to="/articles" class="text-link"
          >全部文章<Icon name="right" :size="17"
        /></RouterLink>
        <RouterLink to="/moments" class="text-link"
          >全部日常<Icon name="right" :size="17"
        /></RouterLink>
      </div>
    </div>
    <div v-if="loading" class="loading-panel" role="status">正在整理文字…</div>
    <div v-else-if="writingError" class="error-panel" role="alert">
      {{ writingError }} <button class="text-link" @click="load">重试</button>
    </div>
    <div v-else-if="writings.length" class="writing-list">
      <ContentCard
        v-for="c in writings"
        :key="c.id"
        :content="c"
        home-preview
      />
    </div>
    <div v-else class="empty-panel writing-empty">
      <span class="empty-doodle"><Icon name="edit" :size="31" /></span>
      <h3>这里似乎无人来过~</h3>
      <p>一些技术分享，一些日常片刻。<br />会写在这里。</p>
    </div>
    <InfiniteLoader
      v-if="!loading && !writingError && writings.length"
      :has-more="hasMore"
      :loading="loadingMore"
      :error="moreError"
      @load="loadMore"
    />
  </section>
</template>
<style scoped>
.about-actions {
  display: flex;
  align-items: center;
  gap: 6px clamp(12px, 2vw, 28px);
  flex-wrap: wrap;
  margin-top: 20px;
}
.timeline-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 36px;
  font-size: 14px;
  font-weight: 800;
}
.timeline-link span {
  background: linear-gradient(100deg, #1867bc, #9852cc, #e24a39, #1867bc);
  background-size: 160% 100%;
  background-clip: text;
  color: transparent;
  transition: background-position 0.36s ease-out;
}
[data-theme="dark"] .timeline-link span {
  filter: brightness(1.65);
}
.timeline-link svg {
  transition: transform 0.3s ease-out;
}
.timeline-link:is(:hover, :focus-visible) svg {
  transform: translateY(-3px) rotate(-18deg);
}
.timeline-link:is(:hover, :focus-visible) span {
  background-position: 100% 50%;
}
@media (max-width: 450px) {
  .about-actions {
    column-gap: 10px;
  }
  .about-actions .text-link {
    gap: 3px;
    font-size: 12px;
  }
}
.home-writing-links {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 20px;
}
</style>

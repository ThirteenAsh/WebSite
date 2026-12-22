<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from "vue";
import { useRoute } from "vue-router";
import { site } from "../lib/api";
import { measurePage } from "../lib/traffic";
import Icon from "../components/Icon.vue";
const route = useRoute(),
  menu = ref(false),
  dark = ref(false);
const navigation = ref<HTMLElement>();
watch(
  () => route.path,
  (path, _, cleanup) => {
    if (/^\/(projects|articles|moments|search)?$/.test(path))
      cleanup(measurePage(path.slice(1) || "home").stop);
  },
  { immediate: true },
);
const mobileNavigation = ref<HTMLElement>();
const menuButton = ref<HTMLButtonElement>();
function closeMenuOutside(event: PointerEvent) {
  if (!menu.value) return;
  const path = event.composedPath();
  if (
    (mobileNavigation.value && path.includes(mobileNavigation.value)) ||
    (menuButton.value && path.includes(menuButton.value))
  )
    return;
  menu.value = false;
}
const indicator = ref({
  transform: "translateX(0px)",
  width: "12px",
  opacity: 0,
});
const indicatorReady = ref(false);
const activeSection = computed(() => {
  if (route.path === "/") return "/";
  if (route.path === "/timeline") return "/timeline";
  if (/^\/projects(?:\/|$)/.test(route.path)) return "/projects";
  if (/^\/articles(?:\/|$)/.test(route.path)) return "/articles";
  if (/^\/moments(?:\/|$)/.test(route.path)) return "/moments";
  return "";
});
let navObserver: ResizeObserver | undefined;
let navFrame = 0;
function alignIndicator() {
  const link = navigation.value?.querySelector<HTMLElement>(
    `a[data-nav="${activeSection.value}"]`,
  );
  if (!link || !link.offsetWidth) {
    indicator.value = { ...indicator.value, opacity: 0 };
    return;
  }
  const width = Math.max(12, Math.min(28, link.offsetWidth * 0.4));
  indicator.value = {
    transform: `translateX(${link.offsetLeft + (link.offsetWidth - width) / 2}px)`,
    width: `${width}px`,
    opacity: 1,
  };
}
try {
  dark.value = localStorage.getItem("dev-notes-theme") === "dark";
} catch {
  /* 本地存储不可用时使用浅色 */
}
function applyTheme() {
  document.documentElement.dataset.theme = dark.value ? "dark" : "light";
  document
    .querySelector('meta[name="theme-color"]')
    ?.setAttribute("content", dark.value ? "#211f1b" : "#fff4dd");
}
function toggleTheme() {
  dark.value = !dark.value;
  applyTheme();
  try {
    localStorage.setItem("dev-notes-theme", dark.value ? "dark" : "light");
  } catch {
    /* 可继续切换 */
  }
}
async function load() {
  try {
    await site.load();
  } catch {
    // site.load 已记录错误，由首页介绍或其他页面的提示展示。
  }
}
applyTheme();
onMounted(load);
onMounted(() =>
  document.addEventListener("pointerdown", closeMenuOutside, true),
);
onMounted(async () => {
  await nextTick();
  alignIndicator();
  navFrame = requestAnimationFrame(() => {
    indicatorReady.value = true;
  });
  navObserver = new ResizeObserver(alignIndicator);
  if (navigation.value) navObserver.observe(navigation.value);
  document.fonts.ready.then(alignIndicator);
});
onBeforeUnmount(() => {
  document.removeEventListener("pointerdown", closeMenuOutside, true);
  navObserver?.disconnect();
  cancelAnimationFrame(navFrame);
});
watch(activeSection, () => nextTick(alignIndicator));
watch(
  () => route.fullPath,
  () => {
    menu.value = false;
  },
);
</script>
<template>
  <a class="skip-link" href="#main-content">跳到主要内容</a>
  <div class="public-shell">
    <header
      class="site-header wrap"
      :class="{ 'home-header': route.path === '/' }"
    >
      <RouterLink to="/" class="brand"
        ><img
          :src="site.settings?.avatar_url || '/avatar.jpg'"
          alt=""
          width="44"
          height="44"
        /><span class="brand-name">{{
          site.settings?.name || "ThirteenAsh"
        }}</span
        ><span class="brand-dot">.</span></RouterLink
      >
      <nav ref="navigation" class="desktop-nav" aria-label="主导航">
        <RouterLink
          to="/"
          data-nav="/"
          :class="{ active: activeSection === '/' }"
          ><span class="nav-label">首页</span></RouterLink
        >
        <RouterLink
          to="/timeline"
          data-nav="/timeline"
          :class="{ active: activeSection === '/timeline' }"
          ><span class="nav-label">时间线</span></RouterLink
        >
        <RouterLink
          to="/projects"
          data-nav="/projects"
          :class="{ active: activeSection === '/projects' }"
          ><span class="nav-label">项目</span></RouterLink
        >
        <RouterLink
          to="/articles"
          data-nav="/articles"
          :class="{ active: activeSection === '/articles' }"
          ><span class="nav-label">文章</span></RouterLink
        >
        <RouterLink
          to="/moments"
          data-nav="/moments"
          :class="{ active: activeSection === '/moments' }"
          ><span class="nav-label">日常</span></RouterLink
        >
        <span
          class="nav-indicator"
          :class="{ 'is-ready': indicatorReady }"
          :style="indicator"
          aria-hidden="true"
        />
      </nav>
      <div class="header-actions">
        <RouterLink to="/search" class="icon-btn" aria-label="搜索"
          ><Icon name="search" /></RouterLink
        ><button
          class="icon-btn theme-btn"
          :aria-label="dark ? '切换为浅色模式' : '切换为深色模式'"
          @click="toggleTheme"
        >
          <Icon :name="dark ? 'sun' : 'moon'" /></button
        ><button
          ref="menuButton"
          class="icon-btn mobile-menu"
          :aria-expanded="menu"
          :aria-label="menu ? '收起导航' : '展开导航'"
          aria-controls="mobile-navigation"
          @click="menu = !menu"
        >
          <Icon :name="menu ? 'close' : 'menu'" />
        </button>
      </div>
      <Transition name="mobile-nav">
        <nav
          v-if="menu"
          ref="mobileNavigation"
          id="mobile-navigation"
          class="mobile-nav"
          aria-label="手机导航"
        >
          <RouterLink to="/">首页</RouterLink
          ><RouterLink to="/timeline">时间线</RouterLink
          ><RouterLink to="/projects">作品集</RouterLink
          ><RouterLink to="/articles">文章</RouterLink
          ><RouterLink to="/moments">日常</RouterLink>
        </nav>
      </Transition>
    </header>
    <main id="main-content" class="wrap public-main">
      <div
        v-if="site.error && route.path !== '/'"
        class="error-panel"
        role="alert"
      >
        {{ site.error }}
        <button class="text-link" :disabled="site.loading" @click="load">
          {{ site.loading ? "正在连接…" : "重新连接" }}
        </button>
      </div>
      <RouterView v-slot="{ Component, route: pageRoute }"
        ><Transition name="page" mode="out-in"
          ><div :key="pageRoute.path" class="route-page">
            <component :is="Component" /></div></Transition
      ></RouterView>
    </main>
    <footer class="site-footer wrap">
      <div>
        <strong>{{ site.settings?.name || "ThirteenAsh" }}</strong
        ><span
          >© {{ new Date().getFullYear()
          }}<template v-if="site.settings?.copyright_text">
            · {{ site.settings.copyright_text }}</template
          ></span
        >
      </div>
      <div class="footer-links">
        <a
          v-if="site.settings?.github_url"
          :href="site.settings.github_url"
          target="_blank"
          rel="noopener noreferrer"
          >GitHub<Icon name="arrow" :size="14" /></a
        ><a href="#main-content">回到顶部 ↑</a>
      </div>
      <nav
        v-if="
          (site.settings?.icp_visible !== false && site.settings?.icp_number) ||
          (site.settings?.police_visible !== false &&
            site.settings?.police_number)
        "
        class="footer-registration"
        aria-label="网站备案信息"
      >
        <component
          :is="site.settings?.icp_url ? 'a' : 'span'"
          v-if="
            site.settings?.icp_visible !== false && site.settings?.icp_number
          "
          class="footer-registration-item"
          :href="site.settings.icp_url || undefined"
          :target="site.settings.icp_url ? '_blank' : undefined"
          :rel="site.settings.icp_url ? 'noopener noreferrer' : undefined"
          >{{ site.settings.icp_number }}</component
        >
        <component
          :is="site.settings?.police_url ? 'a' : 'span'"
          v-if="
            site.settings?.police_visible !== false &&
            site.settings?.police_number
          "
          class="footer-registration-item"
          :href="site.settings.police_url || undefined"
          :target="site.settings.police_url ? '_blank' : undefined"
          :rel="site.settings.police_url ? 'noopener noreferrer' : undefined"
          ><img src="/beian-police.png" alt="" width="15" height="16" />{{
            site.settings.police_number
          }}</component
        >
      </nav>
    </footer>
  </div>
</template>

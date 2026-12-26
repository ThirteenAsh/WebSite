<script setup lang="ts">
import { useRoute, useRouter } from "vue-router";
import { api, session, errorMessage } from "../lib/api";
import { showError } from "../lib/dialogs";
import Icon from "../components/Icon.vue";
const route = useRoute(),
  router = useRouter();
document.documentElement.dataset.theme = "light";
const nav = [
  { path: "/admin", label: "工作台", icon: "grid" },
  { path: "/admin/projects", label: "作品管理", icon: "code" },
  { path: "/admin/videos", label: "视频管理", icon: "video" },
  { path: "/admin/contents", label: "文章管理", icon: "book" },
  { path: "/admin/moments", label: "日常管理", icon: "image" },
  { path: "/admin/timeline", label: "时间线管理", icon: "pulse" },
  { path: "/admin/media", label: "图片库", icon: "image" },
  { path: "/admin/settings", label: "站点设置", icon: "settings" },
];
async function logout() {
  try {
    await api("/admin/logout", { method: "POST" });
    session.clear();
    router.push("/admin/login");
  } catch (e) {
    void showError(errorMessage(e), "退出登录未成功");
  }
}
</script>
<template>
  <div
    class="admin-shell"
    :class="{
      'admin-shell--moment-editor': route.meta.momentEditor,
    }"
  >
    <aside class="admin-sidebar">
      <RouterLink to="/admin" class="admin-brand"
        ><span class="admin-logo"><Icon name="code" :size="23" /></span>
        <div>ThirteenAsh<small>创作后台</small></div></RouterLink
      >
      <p class="sidebar-caption">WORKSPACE</p>
      <nav aria-label="后台导航">
        <RouterLink
          v-for="item in nav"
          :key="item.path"
          :to="item.path"
          :class="{
            selected:
              item.path === '/admin'
                ? route.path === '/admin'
                : route.path.startsWith(item.path),
          }"
          ><Icon :name="item.icon" />{{ item.label }}</RouterLink
        >
      </nav>
      <div class="sidebar-bottom">
        <RouterLink
          to="/"
          target="_blank"
          title="打开个人空间"
          aria-label="打开个人空间"
          ><Icon name="arrow" :size="17" /><span>打开个人空间</span></RouterLink
        ><button @click="logout" title="退出登录" aria-label="退出登录">
          <Icon name="logout" :size="17" /><span>退出登录</span></button
        ><span class="sidebar-user"
          ><i class="status-dot" />{{ session.username }}</span
        >
      </div>
    </aside>
    <div class="admin-workspace">
      <main class="admin-main">
        <RouterView v-slot="{ Component, route: pageRoute }"
          ><Transition name="admin-page" mode="out-in"
            ><div :key="pageRoute.path" class="route-page">
              <component :is="Component" /></div></Transition
        ></RouterView>
      </main>
    </div>
  </div>
</template>
<style scoped>
@media (min-width: 1100px) {
  .admin-sidebar {
    overflow-y: auto;
  }
}
@media (max-width: 1099px) {
  .admin-shell {
    min-width: 0;
    display: block;
  }
  .admin-sidebar {
    position: static;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    width: 100%;
    gap: 12px;
    padding: 14px clamp(12px, 4vw, 28px) 16px;
    border-right: 0;
    border-bottom: 1px solid var(--line-dark);
  }
  .sidebar-caption,
  .sidebar-user,
  .sidebar-bottom :is(a, button) span {
    display: none;
  }
  .sidebar-bottom {
    grid-area: 1/2;
    display: flex;
    align-items: center;
    margin: 0;
    padding: 0;
    border: 0;
    gap: 6px;
  }
  .sidebar-bottom > :is(a, button) {
    width: 40px;
    height: 40px;
    justify-content: center;
    background: var(--paper);
    border: 1px solid var(--line-dark);
    border-radius: 9px;
    color: var(--ink);
  }
  .admin-sidebar nav {
    grid-column: 1/-1;
    grid-template-columns: repeat(8, minmax(0, 1fr));
    gap: 6px;
  }
  .admin-sidebar nav a {
    gap: 6px;
    justify-content: center;
    padding: 9px 0;
    min-height: 42px;
  }
  .admin-workspace {
    width: 100%;
    margin: 0;
    min-width: 0;
  }
  .admin-main {
    padding: 22px clamp(12px, 4vw, 28px) max(36px, env(safe-area-inset-bottom));
  }
}
@media (max-width: 850px) {
  .admin-sidebar nav {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
  .admin-sidebar nav a {
    font-size: 12px;
    gap: 4px;
  }
  .admin-sidebar nav svg {
    width: 17px;
  }
}
@media (max-width: 760px) {
  .admin-shell--moment-editor .admin-sidebar {
    display: none;
  }
  .admin-shell--moment-editor .admin-main {
    padding: 14px 14px max(24px, env(safe-area-inset-bottom));
  }
}
</style>

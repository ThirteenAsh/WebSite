import { createRouter, createWebHistory } from "vue-router";
import { session } from "../lib/api";
import PublicLayout from "../layouts/PublicLayout.vue";
import HomeView from "../views/HomeView.vue";
import ListingView from "../views/ListingView.vue";
import DetailView from "../views/DetailView.vue";
import MomentsView from "../views/MomentsView.vue";
import LoginView from "../views/admin/LoginView.vue";
import AdminLayout from "../layouts/AdminLayout.vue";
import DashboardView from "../views/admin/DashboardView.vue";
import ManageView from "../views/admin/ManageView.vue";
import EditorView from "../views/admin/EditorView.vue";
import MomentEditorView from "../views/admin/MomentEditorView.vue";
import MediaView from "../views/admin/MediaView.vue";
import SettingsView from "../views/admin/SettingsView.vue";

// 详情页退出动画和异步列表加载期间，页面高度可能不足以恢复历史位置。
function restoreListPosition(left: number, top: number) {
  const observer = new ResizeObserver(restore);
  const timer = window.setTimeout(stop, 5000);
  const events = ["wheel", "touchstart", "pointerdown", "keydown"];
  const removeGuard = router.beforeEach(stop);
  function stop() {
    observer.disconnect();
    clearTimeout(timer);
    removeGuard();
    for (const event of events) window.removeEventListener(event, stop);
  }
  function restore() {
    if (
      !document.querySelector(
        ".public-main .results-heading, .public-main .writing-list, .public-main .writing-empty, .public-main .error-panel",
      )
    )
      return;
    window.scrollTo({ left, top, behavior: "instant" });
    if (Math.abs(window.scrollY - top) < 1) stop();
  }
  for (const event of events)
    window.addEventListener(event, stop, { passive: true });
  observer.observe(document.body);
}

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior(to, from, saved) {
    if (
      saved &&
      saved.top > 0 &&
      from.matched.some(
        (record) => record.components?.default === DetailView,
      ) &&
      ["/", "/projects", "/articles", "/search"].includes(to.path)
    ) {
      restoreListPosition(saved.left, saved.top);
      return;
    }
    if (saved) return saved;
    if (to.fullPath === from.fullPath) return;
    // 作品分类在原位切换，搜索和翻页仍使用正常的回顶行为。
    if (
      to.path === "/projects" &&
      from.path === to.path &&
      to.query.type !== from.query.type &&
      to.query.q === from.query.q
    )
      return;
    // 时间线按滚动位置切换开场，不能让上一页的平滑回顶触发它。
    if (to.path === "/timeline") return { top: 0, behavior: "instant" };
    return { top: 0 };
  },
  routes: [
    {
      path: "/",
      component: PublicLayout,
      children: [
        { path: "", component: HomeView, meta: { title: "首页" } },
        {
          path: "projects",
          component: ListingView,
          props: { mode: "projects" },
          meta: { title: "作品集" },
        },
        {
          path: "articles",
          component: ListingView,
          props: { mode: "articles" },
          meta: { title: "文章" },
        },
        { path: "moments", component: MomentsView, meta: { title: "日常" } },
        {
          path: "timeline",
          component: () => import("../views/TimelineView.vue"),
          meta: { title: "时间线" },
        },
        {
          path: "search",
          component: ListingView,
          props: { mode: "search" },
          meta: { title: "搜索" },
        },
        { path: "projects/:id", component: DetailView },
        { path: "articles/:id", component: DetailView },
        { path: "moments/:id", component: DetailView, meta: { title: "日常" } },
        {
          path: ":pathMatch(.*)*",
          component: () => import("../views/NotFoundView.vue"),
          meta: { title: "页面不存在" },
        },
      ],
    },
    {
      path: "/admin/login",
      component: LoginView,
      meta: { title: "管理员登录" },
    },
    {
      path: "/admin",
      component: AdminLayout,
      meta: { admin: true },
      children: [
        { path: "", component: DashboardView, meta: { title: "工作台" } },
        {
          path: "projects",
          component: ManageView,
          props: { section: "projects" },
          meta: { title: "作品管理", section: "projects" },
        },
        {
          path: "projects/new",
          component: EditorView,
          meta: { title: "新建作品", section: "projects" },
        },
        {
          path: "projects/:id",
          component: EditorView,
          meta: { title: "编辑作品", section: "projects" },
        },
        {
          path: "videos",
          component: ManageView,
          props: { section: "videos" },
          meta: { title: "视频管理", section: "videos" },
        },
        {
          path: "videos/new",
          component: EditorView,
          meta: { title: "新建视频", section: "videos" },
        },
        {
          path: "videos/:id",
          component: EditorView,
          meta: { title: "编辑视频", section: "videos" },
        },
        {
          path: "contents",
          component: ManageView,
          props: { section: "articles" },
          beforeEnter: (to) =>
            to.query.kind === "project"
              ? {
                  path: "/admin/projects",
                  query: { ...to.query, kind: undefined },
                }
              : to.query.kind === "moment"
                ? {
                    path: "/admin/moments",
                    query: { ...to.query, kind: undefined },
                  }
                : true,
          meta: { title: "文章管理", section: "articles" },
        },
        {
          path: "contents/new",
          component: EditorView,
          beforeEnter: (to) =>
            to.query.kind === "project"
              ? { path: "/admin/projects/new" }
              : to.query.kind === "moment"
                ? { path: "/admin/moments/new" }
                : true,
          meta: { title: "新建文章", section: "articles" },
        },
        {
          path: "contents/:id",
          component: EditorView,
          meta: { title: "编辑文章", section: "articles" },
        },
        {
          path: "moments",
          component: ManageView,
          props: { section: "moments" },
          meta: { title: "日常管理", section: "moments" },
        },
        {
          path: "moments/new",
          component: MomentEditorView,
          meta: { title: "记录日常", section: "moments", momentEditor: true },
        },
        {
          path: "moments/:id",
          component: MomentEditorView,
          meta: { title: "编辑日常", section: "moments", momentEditor: true },
        },
        {
          path: "github",
          redirect: { path: "/admin/projects", query: { view: "github" } },
        },
        { path: "media", component: MediaView, meta: { title: "图片库" } },
        {
          path: "timeline",
          component: () => import("../views/admin/TimelineEditor.vue"),
          meta: { title: "时间线管理" },
        },
        {
          path: "settings",
          component: SettingsView,
          meta: { title: "站点设置" },
        },
      ],
    },
  ],
});
router.beforeEach(async (to) => {
  // 保留原视频管理、精选和新建入口的书签。
  if (
    (to.path === "/admin/projects" || to.path === "/admin/projects/new") &&
    to.query.type === "video"
  ) {
    return {
      path: to.path.replace("/admin/projects", "/admin/videos"),
      query: { ...to.query, type: undefined, view: undefined },
      replace: true,
    };
  }
  if (to.matched.some((r) => r.meta.admin)) {
    try {
      await session.check();
    } catch {
      return { path: "/admin/login", query: { next: to.fullPath } };
    }
  }
});
router.afterEach((to) => {
  document.title = `${to.meta.title || "创作记录"} · ThirteenAsh`;
});
export default router;

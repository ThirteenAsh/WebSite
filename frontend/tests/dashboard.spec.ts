import { test, expect } from "@playwright/test";
import { blankContent } from "../src/lib/types";

test("工作台展示流量、切换周期、检查外链和确认清理", async ({ page }) => {
  const deleted: string[] = [];
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const article = {
    id: 2,
    kind: "article",
    title: "深入理解 Linux I/O 多路复用",
    views: 62,
    seconds: 7420,
    depth: [60, 52, 46, 40],
    liked: 8,
  };
  const project = {
    id: 1,
    kind: "project",
    title: "KeySpace · API Key 管理",
    views: 37,
    exposures: 80,
    github: 32,
    demo: 20,
    downloads: 9,
  };
  const traffic = {
    pv: 186,
    uv: 79,
    active: 4,
    likes: 12,
    time: "16:32:05",
    trend: [84, 125, 106, 194, 163, 251, 186].map((pv, i) => ({
      pv,
      uv: [34, 87, 69, 85, 61, 110, 79][i],
      label: "12/" + (15 + i),
    })),
    ranks: [
      article,
      project,
      { ...project, id: 5, title: "EmoG · 情绪分析工程", views: 29 },
      { id: 3, kind: "moment", title: "校园日常", views: 18 },
    ],
    recent: [
      article,
      project,
      { title: "首页" },
      { title: "作品集" },
      article,
    ].map(({ title }, i) => ({
      at: "12/21 16:" + (32 - i * 3),
      title,
      source: i % 2 ? "直接 / 未知" : "github.com",
      os: i % 2 ? "iOS" : "Windows",
      browser: i % 2 ? "Safari" : "Edge",
    })),
    groups: {
      source: {
        "github.com": 503,
        "直接 / 未知": 352,
        "bing.com": 141,
        "baidu.com": 113,
      },
      os: { Windows: 603, Android: 340, iOS: 166 },
      device: { 电脑: 603, 手机: 496, 平板: 10 },
      browser: { Chrome: 512, Edge: 431, Safari: 166 },
    },
  };
  await page.route("**/api/**", (route) => {
    const url = new URL(route.request().url());
    const path = url.pathname;
    if (path === "/api/admin/me")
      return route.fulfill({
        json: { username: "tester", csrf_token: "test" },
      });
    if (path === "/api/admin/traffic") return route.fulfill({ json: traffic });
    if (path === "/api/admin/tasks")
      return route.fulfill({
        json: {
          drafts: [article],
          sync: {
            at: "2026-12-21T04:00:00Z",
            errors: ["example/demo: 仓库不可用"],
          },
          storage: true,
          latency: 2,
          unused: deleted.length
            ? []
            : [
                {
                  id: 55,
                  url: "/avatar.jpg",
                  created_at: "2021-01-01",
                  original_name: "old.jpg",
                  size_bytes: 100,
                },
              ],
        },
      });
    if (path === "/api/admin/check-links")
      return route.fulfill({
        json: {
          checked: 1,
          total: 1,
          issues: [
            {
              ...article,
              reason: "已失效 · 404",
              url: "https://example.com/old",
            },
          ],
        },
      });
    if (route.request().method() === "DELETE") deleted.push(path);
    return route.fulfill({ json: { ok: true } });
  });
  await page.goto("/admin");
  await expect(page.getByText("今日浏览 PV").locator("..")).toContainText(
    "186",
  );
  await expect(page.locator("table").first()).toContainText("40%");
  await expect(page.locator("table").last()).toContainText("20%");
  await page.screenshot({
    path: "../.local/dashboard-desktop.png",
    fullPage: true,
    animations: "disabled",
  });
  await page.getByRole("link", { name: "1 项异常 ↓" }).press("Enter");
  await expect(page.locator("#tasks")).toBeFocused();
  await expect(page.locator("#tasks")).toBeInViewport();
  await page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({
    path: "../.local/dashboard-mobile.png",
    animations: "disabled",
    fullPage: true,
  });
  await page.getByRole("button", { name: "30 天" }).click();
  await expect(page.getByText("近 30 天 · 详情页浏览量")).toBeVisible();
  for (const width of [390, 960, 1280, 390]) {
    await page.setViewportSize({ width, height: 844 });
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBeTruthy();
  }
  await page.getByText("检查外链", { exact: true }).click();
  await expect(page.getByText("已失效 · 404")).toBeVisible();
  await page.getByText("查看并清理图片").click();
  await page.getByText("一键删除选中图片", { exact: false }).click();
  await page.getByRole("button", { name: "取消", exact: true }).click();
  expect(deleted).toEqual([]);
  await page.getByText("一键删除选中图片", { exact: false }).click();
  await page.getByRole("button", { name: "永久删除", exact: true }).click();
  await expect(page.getByText("没有可清理的图片")).toBeVisible();
  expect(deleted).toEqual(["/api/admin/uploads/55"]);
  expect(errors).toEqual([]);
});

test("访客详情阅读和作品外链按本次浏览更新", async ({ page }) => {
  const events: {
    page?: string;
    visit: string;
    liked?: boolean;
    depth?: number;
    github?: boolean;
    demo?: boolean;
    downloads?: number;
  }[] = [];
  await page.route("**/api/**", (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === "/api/site")
      return route.fulfill({
        json: { settings: { name: "ThirteenAsh", skills: [] }, counts: {} },
      });
    if (path === "/api/traffic") events.push(route.request().postDataJSON());
    if (path === "/api/contents/2" || path === "/api/contents/1") {
      const article = path.endsWith("2");
      return route.fulfill({
        json: {
          ...blankContent(article ? "article" : "project"),
          title: "示例",
          id: article ? 2 : 1,
          body: "测试正文。\n\n".repeat(65),
          status: "published",
          repo_url: "/avatar.jpg",
          release_url: "/avatar.jpg",
          demo_url: "/avatar.jpg",
        },
      });
    }
    return route.fulfill({
      json: { view_count: 1, liked: true, like_count: 1 },
    });
  });
  await page.goto("/articles/2");
  await expect(page.locator(".detail-end")).toBeAttached();
  await page.locator(".detail-end").scrollIntoViewIfNeeded();
  await page.getByRole("button", { name: "点赞", exact: true }).click();
  await expect
    .poll(() =>
      events.some(
        (e) => e.liked && e.depth === 100 && e.visit === events[0].visit,
      ),
    )
    .toBeTruthy();
  await page.goto("/projects/1");
  for (const text of ["GitHub 仓库", "在线体验", "版本与下载"]) {
    await page.getByRole("link", { name: text }).evaluate((el) => {
      el.addEventListener("click", (e) => e.preventDefault());
      el.click();
    });
  }
  await expect
    .poll(() => events.some((e) => e.github && e.demo && e.downloads === 1))
    .toBeTruthy();
  expect(events.filter((e) => e.page).map((e) => e.page)).toEqual([
    "article",
    "project",
  ]);
});

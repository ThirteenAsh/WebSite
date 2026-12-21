import { test, expect } from "@playwright/test";
import { blankContent, type Content } from "../src/lib/types";

test.use({
  viewport: { width: 390, height: 844 },
  hasTouch: true,
  reducedMotion: "reduce",
});
test("窄屏后台导航、管理卡片、编辑器、图片库和设置无需横向滚动", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  const content = (kind: Content["kind"], id: number) => ({
    ...blankContent(kind),
    kind,
    id,
    title:
      id === 1
        ? "KeySpace · API Key 管理"
        : "深入理解 Linux I/O 多路复用与事件驱动模型",
    body: "分享最近开发的作品。",
    status: "published",
    view_count: 1234,
    like_count: 56,
    featured: true,
    updated_at: "2026-11-06T01:00:00Z",
    repo_url: "https://github.com/example/project",
    repo_full_name: "example/project",
    repo_name: "KeySpace",
    demo_url: "https://example.com",
  });
  const image = {
    id: 1,
    original_name: "project-screenshot-example-with-a-long-file-name.webp",
    url: "/avatar.jpg",
    width: 640,
    height: 480,
    size_bytes: 26300,
  };
  await page.route("**/api/**", (route) => {
    const url = new URL(route.request().url());
    const path = url.pathname.slice(11);
    let json: unknown = {};
    switch (path) {
      case "me":
        if (route.request().frame().url().endsWith("/login"))
          return route.fulfill({ status: 401, json: { error: "未登录" } });
        json = { username: "tester", csrf_token: "test" };
        break;
      case "projects/order":
        json = {
          items: [
            { id: 2, sort_order: 1 },
            { id: 1, sort_order: 2 },
          ],
        };
        break;
      case "contents": {
        const kind = url.searchParams.get("kind") as Content["kind"];
        json = {
          items: [content(kind, 1), content(kind, 2)],
          page: 1,
          pages: 2,
          total: 21,
        };
        break;
      }
      case "contents/1":
        json = content("project", 1);
        break;
      case "contents/2":
        json = content("article", 2);
        break;
      case "settings":
        json = {
          name: "ThirteenAsh",
          skills: ["Go", "Vue"],
          avatar_url: "/avatar.jpg",
        };
        break;
      case "github/repos":
        json = {
          items: [
            {
              id: 1,
              name: "project-management-tool-example",
              language: "TypeScript",
              description: "个人项目管理",
              pushed_at: "2026-11-06T01:00:00Z",
            },
          ],
        };
        break;
      case "uploads":
        json = { items: [image], page: 1, pages: 2, total: 21 };
        break;
      case "uploads/groups":
        json = [];
        break;
    }
    return route.fulfill({ json });
  });
  for (const [route, selector] of [
    ["projects", ".project-order-controls"],
    ["contents", ".record-title"],
    ["moments", ".record-title"],
    ["projects?view=github", ".repo-choice"],
    ["projects/1", ".repo-card-editor"],
    ["contents/2", ".editor-source"],
    ["moments/new", ".moment-composer"],
    ["media", ".media-card"],
    ["settings", ".settings-panel"],
    ["login", ".login-card"],
  ] as const) {
    await page.goto("/admin/" + route);
    await expect(page.locator(selector).first()).toBeVisible();
    for (const width of [320, 768, 960, 390]) {
      await page.setViewportSize({ width, height: 844 });
      const overflow = await page.evaluate(() =>
        [
          ...document.querySelectorAll<HTMLElement>(
            ".admin-sidebar nav a,.admin-main button,.admin-main .btn,.admin-main input,.admin-main textarea,.content-table-scroll,.admin-main .panel-heading,.login-card",
          ),
        ]
          .filter((el) => {
            const r = el.getBoundingClientRect();
            return (
              r.width > 0 &&
              (r.left < -1 ||
                r.right > innerWidth + 1 ||
                (el.matches(".content-table-scroll") &&
                  el.scrollWidth > el.clientWidth + 1))
            );
          })
          .map((el) => el.className + " " + el.textContent?.slice(0, 25)),
      );
      expect.soft(overflow, route + " " + width).toEqual([]);
      expect
        .soft(
          await page.evaluate(
            () => document.documentElement.scrollWidth <= innerWidth,
          ),
          route + " " + width,
        )
        .toBeTruthy();
    }
    await page.screenshot({
      path:
        "../.local/admin-mobile-" + route.replace(/[^a-z0-9]/g, "-") + ".png",
      animations: "disabled",
    });
    if (route === "projects") {
      await expect(
        page.getByRole("button", { name: /下移/ }).first(),
      ).toBeEnabled();
      await page.getByRole("button", { name: /下移/ }).first().tap();
      await expect(page.locator(".table-title").first()).toContainText("Linux");
      await page.getByRole("link", { name: "文章管理", exact: true }).tap();
      await expect(page).toHaveURL(/admin\/contents$/);
    }
    if (route === "contents/2") {
      await page.getByRole("button", { name: "插入图片" }).tap();
      await expect(
        page.locator(".media-dialog[open] .media-card"),
      ).toBeVisible();
      await page.getByRole("button", { name: "关闭图片选择" }).tap();
    }
    if (route === "media") {
      await page.getByRole("button", { name: "归类", exact: true }).tap();
      const dialog = page.locator(".media-group-dialog");
      await expect(dialog).toBeVisible();
      expect(
        await dialog.evaluate((el) => el.scrollWidth <= el.clientWidth),
      ).toBeTruthy();
      await page.getByRole("button", { name: "关闭图片归类" }).tap();
    }
  }
  expect(errors).toEqual([]);
});

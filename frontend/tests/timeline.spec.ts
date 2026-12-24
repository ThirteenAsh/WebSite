import { test, expect } from "@playwright/test";
import type { TimelineEntry } from "../src/lib/types";

test("文字保持静止，照片随滚动聚拢，纸飞机沿虚线往返", async ({ page }) => {
  await page.route("**/api/**", (route) =>
    route.fulfill({
      json: {
        settings: { name: "ThirteenAsh" },
        entries: Array.from({ length: 4 }, (_, i) => ({
          period: String(2020 + i),
          title: "记忆",
          body: "时光",
          first: "/timeline/night.svg",
          second: "/timeline/kite.svg",
        })),
      },
    }),
  );
  await page.goto("/timeline");
  const photos = page.locator(".photos").first();
  const story = page.locator(".story").first();
  await expect(photos.locator("img").first()).toHaveCSS("opacity", "0");
  for (const tag of ["h2", "h3", "p"]) {
    const text = story.locator(tag);
    await expect(text).toHaveCSS("opacity", "1");
    await expect(text).toHaveCSS("translate", "none");
    await expect(text).toHaveCSS("transition-duration", "0s");
  }
  await photos.evaluate((el) =>
    el.scrollIntoView({ block: "center", behavior: "instant" }),
  );
  await expect(photos.locator("img").first()).toHaveCSS("opacity", "1");
  for (const width of [1366, 390]) {
    await page.setViewportSize({ width, height: 820 });
    const trail = page.locator(".trail").first();
    const plane = trail.locator(".plane");
    const scroll = async (top: number) =>
      trail.evaluate(
        (el, t) =>
          window.scrollBy({
            top: el.getBoundingClientRect().top - t,
            behavior: "instant",
          }),
        top,
      );
    const x = () => plane.evaluate((el) => el.getBoundingClientRect().x);
    await scroll(670);
    await expect.poll(x).toBeGreaterThan(width * 0.6);
    await scroll(170);
    await expect.poll(x).toBeLessThan(width * 0.4);
    await scroll(670);
    await expect.poll(x).toBeGreaterThan(width * 0.6);
  }
  await page.emulateMedia({ reducedMotion: "reduce" });
  await expect(page.locator(".plane").first()).toBeHidden();
});

test("等待配置后显示标题，触发前已加载胶卷照片", async ({ page }) => {
  let release!: () => void;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route("**/api/**", async (route) => {
    if (!route.request().url().endsWith("/timeline"))
      return route.fulfill({ json: { settings: { name: "ThirteenAsh" } } });
    await gate;
    return route.fulfill({
      json: {
        titleFirst: "CUSTOM",
        titleSecond: "STORY",
        filmEnabled: true,
        entries: [
          { first: "/timeline/kite.svg", second: "/timeline/night.svg" },
        ],
      },
    });
  });
  await page.goto("/timeline");
  await expect(page.getByText("正在读取时间线…")).toBeAttached();
  await expect(page.locator(".intro h1")).toHaveCount(0);
  release();
  await expect(page.locator(".intro h1 span")).toHaveText(["CUSTOM", "STORY"]);
  await expect
    .poll(() =>
      page
        .locator(".film-frame img")
        .evaluateAll(
          (nodes) =>
            new Set(
              nodes
                .filter((el) => (el as HTMLImageElement).naturalWidth > 0)
                .map((el) => el.getAttribute("src")),
            ).size,
        ),
    )
    .toBe(2);
  await expect(page.locator(".intro")).not.toHaveClass(/active/);
});

test("手机尾部彩带仅随滚动移动，循环接缝连续且不产生横向滚动", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.route("**/api/**", (route) =>
    route.fulfill({
      json: {
        settings: { name: "ThirteenAsh" },
        entries: Array.from({ length: 10 }, (_, i) => ({
          period: String(2010 + i),
          title: "时间线",
        })),
      },
    }),
  );
  await page.goto("/timeline");
  const outro = page.locator(".outro");
  await expect(outro.locator(".repeat")).toHaveCount(6);
  await page.evaluate(() => document.fonts.ready.then(() => true));
  await expect(outro).not.toBeInViewport();
  const tapes = outro.locator(".tape");
  const offsets = () =>
    tapes.evaluateAll((nodes) =>
      nodes.map((node) => node.getBoundingClientRect().left),
    );
  const initial = await offsets();
  await expect(tapes.first()).toHaveCSS("animation-name", "none");
  await page.evaluate(() => window.scrollTo({ top: 100, behavior: "instant" }));
  await expect
    .poll(async () => Math.abs((await offsets())[0]! - initial[0]!))
    .toBeGreaterThan(3);
  expect(Math.abs((await offsets())[1]! - initial[1]!)).toBeGreaterThan(3);
  await page.evaluate(() =>
    window.scrollTo({
      top: document.documentElement.scrollHeight,
      behavior: "instant",
    }),
  );
  await expect(outro).toBeInViewport();
  await expect
    .poll(() => outro.evaluate((el) => el.style.getPropertyValue("--travel")))
    .toBe("0px");
  await expect(outro.locator(".front img").nth(1)).toHaveAttribute(
    "src",
    "/timeline/hello-kitty.png",
  );
  await expect(outro.locator(".front img").nth(1)).toBeInViewport({ ratio: 1 });
  const still = await offsets();
  await page.waitForTimeout(200);
  expect(await offsets()).toEqual(still);
  const seams = await tapes.evaluateAll((nodes) =>
    nodes.map((node) => {
      const sample = (travel: string, i: number) => {
        (node as HTMLElement).style.setProperty("--travel", travel);
        const bounds = node.getBoundingClientRect();
        const x = node.children[i]!.getBoundingClientRect().left;
        return { x, covered: bounds.left <= 0 && bounds.right >= innerWidth };
      };
      const before = sample("calc(100% / 3 - 0.1px)", 1);
      const after = sample(
        "calc(100% / 3 + 0.1px)",
        node.closest(".back") ? 0 : 2,
      );
      (node as HTMLElement).style.removeProperty("--travel");
      return {
        gap: Math.abs(before.x - after.x),
        covered: before.covered && after.covered,
      };
    }),
  );
  for (const seam of seams) {
    expect(seam.gap).toBeLessThan(1);
    expect(seam.covered).toBe(true);
  }
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.emulateMedia({ reducedMotion: "reduce" });
  await expect(outro.locator(".repeat")).toHaveCount(2);
  await expect(tapes.first()).toHaveCSS("animation-name", "none");
});

test("时间线编辑、排序及滚动开场", async ({ page }) => {
  let entries: TimelineEntry[] = [
    {
      period: "2006",
      title: "记录",
      body: "",
      first: "/avatar.jpg",
      second: "",
    },
  ];
  let timeline = {
    titleFirst: "PIECES OF",
    titleSecond: "MY TIMELINE",
    scrollHint: "向下滚动",
    filmEnabled: false,
    heading: "时间线",
    description: "开场",
    entries,
  };
  await page.route("**/api/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === "/api/admin/timeline") {
      expect(route.request().method()).toBe("PUT");
      timeline = route.request().postDataJSON();
    }
    await route.fulfill({
      json: path.endsWith("/timeline")
        ? timeline
        : {
            settings: { name: "ThirteenAsh" },
            username: "tester",
            csrf_token: "test",
          },
    });
  });
  await page.goto("/admin/timeline");
  await page.getByText("新增记录").click();
  const last = page.locator("fieldset section").last();
  await last.getByLabel("时间", { exact: true }).fill("2020");
  await last.getByLabel("标题").fill("新记录");
  await last.getByLabel("内容", { exact: true }).fill("第一行\n第二行");
  await page.locator(".handle").last().dragTo(page.locator(".record").first());
  await expect(last.getByLabel("标题")).toHaveValue("新记录");
  await page.getByRole("button", { name: "开场文案" }).click();
  await page.getByLabel("大标题第一行").fill("DAYS OF");
  await page.getByLabel("大标题第二行").fill("OUR LIVES");
  await page.getByLabel("滚动提示").fill("继续浏览");
  const toggleFilm = page.getByRole("switch", { name: "电影胶卷效果" });
  await expect(toggleFilm).not.toBeChecked();
  await toggleFilm.check();
  await page.getByLabel("开场标题").fill("回忆");
  await page.getByLabel("开场说明").fill("我的故事");
  await page.locator(".record").last().click();
  await expect(last.getByLabel("标题")).toHaveValue("记录");
  await page.getByRole("button", { name: "保存时间线" }).click();
  await expect(page.getByText("时间线已保存")).toBeVisible();
  expect(timeline.entries.map((e) => e.period)).toEqual(["2020", "2006"]);
  await page.goto("/timeline");
  await expect(page.locator("ol h2").first()).toHaveText("2020");
  await expect(page.locator("ol img")).toHaveAttribute("src", "/avatar.jpg");
  const intro = page.locator(".intro");
  await expect(page.locator(".desktop-nav a").nth(1)).toHaveText("时间线");
  await expect(intro.locator("h1 span")).toHaveText(["DAYS OF", "OUR LIVES"]);
  await expect(intro.locator(".hint")).toHaveText("继续浏览");
  await expect(
    intro.locator('.film-frame img[src="/avatar.jpg"]').first(),
  ).toBeAttached();
  await expect(intro.locator(".caption strong")).toHaveText("回忆");
  await expect(intro.locator(".caption p")).toHaveText("我的故事");
  await expect(intro).not.toHaveClass(/active/);
  await page.mouse.wheel(0, 120);
  await expect(intro).toHaveClass(/active/);
  expect(await page.evaluate(() => window.scrollY)).toBe(0);
  const entering = await intro
    .locator(".ribbon")
    .first()
    .evaluateHandle((el) => el.getAnimations()[0]!);
  await page.mouse.wheel(0, 240);
  await expect
    .poll(() => page.evaluate(() => window.scrollY))
    .toBeGreaterThan(0);
  expect(await entering.evaluate((animation) => animation.playState)).toBe(
    "running",
  );
  await expect
    .poll(() =>
      intro
        .locator(".ribbon")
        .first()
        .evaluate((el) => el.getAnimations().length),
    )
    .toBeGreaterThan(0);
  await page.mouse.wheel(0, -480);
  await expect(intro).not.toHaveClass(/active/);
  const toggle = page.getByRole("button", { name: "切换时间线开场动画" });
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(intro.locator(".ribbon .film-frame")).toHaveCount(65);
  await intro
    .locator(".ribbon")
    .first()
    .evaluate((el) => Promise.all(el.getAnimations().map((a) => a.finished)));
  await toggle.click();
  const letter = intro.locator("h1 i").first();
  const timing = await letter.evaluate((el) =>
    el.getAnimations()[0]?.effect?.getTiming(),
  );
  const exit = await intro
    .locator(".ribbon")
    .first()
    .evaluate(
      (el) => Number.parseFloat(getComputedStyle(el).transitionDuration) * 1000,
    );
  expect(timing?.delay).toBeCloseTo(exit * 0.7);
  await expect(letter).toHaveCSS("transform", "none");
  await expect(intro.locator(".caption")).toHaveCSS("opacity", "1");
  await expect(page.locator("ol li:last-child .continued")).toContainText(
    "未完待续",
  );
  await expect(page.locator(".continued")).toHaveCount(1);
  const positions = () =>
    page
      .locator(".outro .tape :is(img,svg)")
      .evaluateAll((nodes) =>
        nodes.map((node) => node.getBoundingClientRect().left),
      );
  await page
    .locator(".outro")
    .evaluate((el) => el.scrollIntoView({ block: "end", behavior: "instant" }));
  await expect(page.locator(".outro")).toBeInViewport();
  const before = await positions();
  await page.mouse.wheel(0, 120);
  await expect
    .poll(async () => (await positions())[0]!)
    .toBeLessThan(before[0]!);
  expect((await positions())[1]!).toBeGreaterThan(before[1]!);
  await page.mouse.wheel(0, -120);
  await expect
    .poll(async () => (await positions())[0]!)
    .toBeCloseTo(before[0]!, 0);
  await page.goto("/admin/timeline");
  await page.getByRole("button", { name: "开场文案" }).click();
  await expect(toggleFilm).toBeChecked();
  await toggleFilm.uncheck();
  await page.getByRole("button", { name: "保存时间线" }).click();
  await expect(page.getByText("时间线已保存")).toBeVisible();
  await page.goto("/timeline");
  await toggle.click();
  await expect(intro.locator(".words")).toHaveCount(5);
  await expect(intro.locator(".film-frame")).toHaveCount(0);
  await expect(intro.locator(".words .spark")).toHaveCount(3);
  await expect(intro.locator(".words img:not(.spark)").first()).toHaveAttribute(
    "src",
    "/avatar.jpg",
  );
});

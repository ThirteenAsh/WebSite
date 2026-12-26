import { expect, test, type Page } from "@playwright/test";
import { blankContent, type Upload } from "../src/lib/types";

async function fixture(page: Page) {
  const state = {
    article: { ...blankContent("article"), id: 42, title: "安装教程" },
    uploads: Array.from({ length: 29 }, (_, i): Upload => ({
      id: i + 1,
      url: `/avatar.jpg?image=${i + 1}`,
      original_name:
        i < 27
          ? `安装步骤-${i + 1}.png`
          : i === 27
            ? "作品封面.png"
            : "待整理.png",
      content_id: i < 27 ? 42 : i === 27 ? 7 : null,
      filename: `${i + 1}.png`,
      size_bytes: 8000,
      width: 640,
      height: 400,
      created_at: "2026-11-06T00:00:00Z",
    })),
    attempts: [] as { name: string; key: string; contentId: number | null }[],
    claimed: [] as number[],
    waitForUpload: undefined as
      ((name: string) => Promise<void> | undefined) | undefined,
  };
  await page.route("**/api/admin/**", async (route) => {
    const request = route.request();
    const { pathname, searchParams } = new URL(request.url());
    if (pathname === "/api/admin/me") {
      return route.fulfill({
        json: { username: "tester", csrf_token: "fixture" },
      });
    }
    if (pathname === "/api/admin/uploads/groups") {
      return route.fulfill({
        json: [
          state.article,
          ...Array.from({ length: 120 }, (_, index) => ({
            id: 100 + index,
            kind: "article",
            title: `归档文章 ${index + 1}`,
          })),
          { id: 7, kind: "project", title: "小工具" },
        ],
      });
    }
    if (pathname === "/api/admin/uploads" && request.method() === "POST") {
      const body = request.postData() || "";
      const name = body.match(/filename="([^"]+)"/)?.[1] || "";
      const key = body.match(/name="upload_key"\r\n\r\n([0-9a-f]+)/)?.[1] || "";
      const contentId =
        Number(body.match(/name="content_id"\r\n\r\n(\d+)/)?.[1]) || null;
      state.attempts.push({ name, key, contentId });
      const id = 29 + state.attempts.length;
      await state.waitForUpload?.(name);
      if (
        name === "retry.png" &&
        state.attempts.filter((item) => item.name === name).length === 1
      ) {
        return route.fulfill({
          status: 503,
          json: { error: "图片暂时无法保存" },
        });
      }
      const image = {
        ...state.uploads[0]!,
        id,
        original_name: name,
        content_id: contentId,
      };
      state.uploads.unshift(image);
      return route.fulfill({ status: 201, json: image });
    }
    if (pathname === "/api/admin/uploads") {
      const scope = searchParams.get("content_id");
      const kind = searchParams.get("kind");
      const q = searchParams.get("q") || "";
      const page = Number(searchParams.get("page")) || 1;
      const items = state.uploads.filter(
        (image) =>
          (!scope || (image.content_id || 0) === Number(scope)) &&
          (!kind ||
            (kind === "unused" && image.id === 29) ||
            (kind === "timeline" && image.timeline) ||
            (image.content_id === 42 && kind === "article") ||
            (image.content_id === 7 && kind === "project")) &&
          image.original_name.includes(q),
      );
      return route.fulfill({
        json: {
          items: items.slice((page - 1) * 24, page * 24),
          total: items.length,
          page,
          pages: Math.ceil(items.length / 24),
        },
      });
    }
    const deletion = pathname.match(/^\/api\/admin\/uploads\/(\d+)$/);
    if (deletion && request.method() === "DELETE") {
      const id = Number(deletion[1]);
      if (id === 2) {
        return route.fulfill({
          status: 409,
          json: { error: "图片仍被内容引用" },
        });
      }
      state.uploads = state.uploads.filter((image) => image.id !== id);
      return route.fulfill({ json: { ok: true } });
    }
    const group = pathname.match(/^\/api\/admin\/uploads\/(\d+)\/group$/);
    if (group) {
      state.uploads.find((image) => image.id === Number(group[1]))!.content_id =
        request.postDataJSON().content_id;
      return route.fulfill({ json: { ok: true } });
    }
    if (pathname === "/api/admin/contents" && request.method() === "POST") {
      const { upload_ids, ...article } = request.postDataJSON();
      state.claimed = upload_ids;
      state.article = { ...article, id: 42 };
      return route.fulfill({ status: 201, json: { id: 42 } });
    }
    return route.fulfill({ json: state.article });
  });
  return state;
}

test("文章发布时间按北京时间保存", async ({ page }) => {
  const state = await fixture(page);
  await page.goto("/admin/contents/new");
  await page.getByLabel("标题", { exact: true }).fill("时间测试");
  await page.getByLabel("发布时间", { exact: true }).fill("2024-05-01T01:30");
  await page.getByRole("button", { name: "发布内容", exact: true }).click();
  await expect
    .poll(() => state.article.published_at)
    .toBe("2024-04-30T17:30:00.000Z");
});
test("时间线分类、压缩与未引用图片筛选", async ({ page }) => {
  const state = await fixture(page);
  state.uploads[0]!.timeline = true;
  await page.route("**/api/admin/uploads/1/compress", (route) =>
    route.fulfill({
      json: { ...state.uploads[0], url: "/avatar.jpg?v=1", size_bytes: 4000 },
    }),
  );
  await page.goto("/admin/media");
  await page.getByRole("combobox", { name: "图片分类" }).click();
  await page.getByRole("option", { name: "时间线", exact: true }).click();
  await expect(page.locator(".media-card")).toHaveCount(1);
  await page.getByRole("button", { name: "压缩 安装步骤-1.png" }).click();
  await page.getByRole("button", { name: "确认压缩" }).click();
  await expect(page.locator(".media-card img")).toHaveAttribute(
    "src",
    "/avatar.jpg?v=1",
  );
  await page.getByText("查找未引用图片").click();
  await expect(page.locator(".media-card")).toContainText("待整理.png");
});
test("选择器默认按当前文章找图，支持分页和大图，后台可以移动分类", async ({
  page,
}) => {
  const state = await fixture(page);
  await page.setViewportSize({ width: 1440, height: 740 });
  await page.goto("/admin/contents/42");
  await page.getByRole("button", { name: "插入图片" }).click();
  const picker = page.getByRole("dialog", { name: "选择图片", exact: true });
  const pickerFilter = picker.getByRole("combobox", { name: "图片分类" });
  await expect(pickerFilter).toHaveText("安装教程");
  await pickerFilter.click();
  const list = picker.getByRole("listbox", { name: "图片分类" });
  expect(
    await list.evaluate(
      (el) => el.scrollHeight > el.clientHeight && el.clientHeight < 320,
    ),
  ).toBe(true);
  const search = picker.getByRole("combobox", { name: "搜索分类标题" });
  await expect(search).toBeFocused();
  await search.fill("归档文章 120");
  await expect(list.getByRole("option")).toHaveText(["归档文章 120"]);
  await search.press("Escape");
  await expect(pickerFilter).toBeFocused();
  await expect(list).toBeHidden();
  await expect(picker).toBeVisible();
  await expect(picker.locator(".media-card")).toHaveCount(24);
  const layout = await picker.evaluate((el) => {
    const inner = el.querySelector<HTMLElement>(".media-dialog-scroll")!;
    const card = el.querySelectorAll(".media-card")[3]!;
    return {
      innerScroll: inner.scrollHeight > inner.clientHeight,
      rightGap:
        el.getBoundingClientRect().right - card.getBoundingClientRect().right,
      overflow: getComputedStyle(el).overflowY,
      shadow: getComputedStyle(el).boxShadow,
    };
  });
  expect(layout.innerScroll).toBeTruthy();
  expect(layout.rightGap).toBeGreaterThan(16);
  expect(layout.overflow).toBe("hidden");
  expect(layout.shadow).not.toBe("none");
  await page.screenshot({ path: "../.local/media-picker-groups.png" });

  const previewButton = picker.getByRole("button", {
    name: "预览 安装步骤-1.png",
    exact: true,
  });
  await previewButton.click();
  const viewer = page.getByRole("dialog", { name: "图片预览", exact: true });
  await expect(viewer.getByRole("img")).toHaveAttribute(
    "src",
    "/avatar.jpg?image=1",
  );
  await expect(viewer.getByRole("link", { name: "打开大图" })).toHaveAttribute(
    "href",
    "/avatar.jpg?image=1",
  );
  await viewer.getByRole("button", { name: "下一张图片" }).click();
  await expect(viewer.getByRole("img")).toHaveAttribute(
    "src",
    "/avatar.jpg?image=2",
  );
  await page.keyboard.press("Escape");
  await expect(viewer).toBeHidden();
  await expect(previewButton).toBeFocused();
  await picker.getByRole("button", { name: "下一页" }).click();
  await expect(picker.locator(".media-card")).toHaveCount(3);
  await pickerFilter.click();
  await list.getByRole("option", { name: "全部图片", exact: true }).click();
  await picker.getByLabel("图片文件名").fill("作品封面");
  await picker.getByRole("button", { name: "搜索", exact: true }).click();
  await expect(picker.locator(".media-card")).toHaveCount(1);
  await expect(
    picker.getByRole("button", { name: "使用 作品封面.png" }),
  ).toBeVisible();
  await picker.getByRole("button", { name: "关闭图片选择" }).click();

  await page.goto("/admin/media");
  const libraryFilter = page.getByRole("combobox", { name: "图片分类" });
  await libraryFilter.click();
  await page.getByRole("option", { name: "未归类", exact: true }).click();
  const unassigned = page.locator(".media-card");
  await expect(unassigned).toHaveCount(1);
  await unassigned.getByRole("button", { name: "归类", exact: true }).click();
  const group = page.getByRole("dialog", { name: "图片归类" });
  await group.getByRole("combobox", { name: "归入分类" }).click();
  const groupSearch = group.getByRole("combobox", { name: "搜索分类标题" });
  await groupSearch.fill("小工具");
  await groupSearch.press("Enter");
  await group.getByRole("button", { name: "保存分类" }).click();
  await expect(unassigned).toHaveCount(0);
  await libraryFilter.click();
  await page.getByRole("combobox", { name: "搜索分类标题" }).fill("小工具");
  await page.getByRole("option", { name: "小工具", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "预览 待整理.png" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "批量上传" }).click();
  const upload = page.getByRole("dialog", { name: "上传图片", exact: true });
  const destination = upload.getByRole("combobox", { name: "上传分类" });
  await expect(destination).toHaveText("小工具");
  await upload.getByLabel("选择图片文件").setInputFiles(
    ["batch.png", "retry.png"].map((name) => ({
      name,
      mimeType: "image/png",
      buffer: Buffer.from("fixture"),
    })),
  );
  await destination.click();
  await upload.getByRole("combobox", { name: "搜索分类标题" }).fill("安装教程");
  await upload.getByRole("option", { name: "安装教程", exact: true }).click();
  await expect(upload).toContainText("上传到 安装教程");
  expect(state.attempts).toEqual([]);
  const gate = Promise.withResolvers<void>();
  state.waitForUpload = () => gate.promise;
  try {
    await upload.getByRole("button", { name: "开始上传", exact: true }).click();
    await expect(destination).toBeDisabled();
  } finally {
    gate.resolve();
  }
  const retry = upload.getByRole("button", { name: "重试失败项", exact: true });
  await expect(retry).toBeEnabled();
  await expect(destination).toBeDisabled();
  await retry.click();
  await expect(upload.getByText("上传完成", { exact: true })).toHaveCount(2);
  await expect(destination).toBeEnabled();
  expect(
    state.attempts.map(({ name, contentId }) => [name, contentId]).sort(),
  ).toEqual([
    ["batch.png", 42],
    ["retry.png", 42],
    ["retry.png", 42],
  ]);
  await upload.getByRole("button", { name: "关闭图片选择" }).click();
  await expect(libraryFilter).toHaveText("小工具");
});

test("按内容类型筛选，批量归类和删除时保留被引用的图片", async ({ page }) => {
  const state = await fixture(page);
  await page.goto("/admin/media");
  const filter = page.getByRole("combobox", { name: "图片分类", exact: true });
  await filter.click();
  await page.getByRole("option", { name: "全部文章", exact: true }).click();
  await expect(page.getByText("27 张图片", { exact: true })).toBeVisible();
  await page
    .getByRole("checkbox", { name: "选择 安装步骤-1.png", exact: true })
    .check();
  await page
    .getByRole("checkbox", { name: "选择 安装步骤-2.png", exact: true })
    .check();
  await page.getByRole("button", { name: "批量归类" }).click();
  const group = page.getByRole("dialog", { name: "图片归类" });
  await expect(group.getByRole("button", { name: "保存分类" })).toBeDisabled();
  await group.getByRole("combobox", { name: "归入分类" }).click();
  await group.getByRole("combobox", { name: "搜索分类标题" }).fill("小工具");
  await group.getByRole("option", { name: "小工具", exact: true }).click();
  await group.getByRole("button", { name: "保存分类" }).click();
  await expect(page.getByText("25 张图片", { exact: true })).toBeVisible();
  await filter.click();
  await page.getByRole("combobox", { name: "搜索分类标题" }).fill("全部作品");
  await page.getByRole("option", { name: "全部作品", exact: true }).click();
  await expect(page.getByText("3 张图片", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "全选本页" }).click();
  await expect(page.getByText("已选 3 张", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "批量删除" }).click();
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "确认删除" })
    .click();
  await expect(
    page.getByRole("alertdialog", { name: "图片删除未完成" }),
  ).toContainText("图片仍被内容引用");
  await page.getByRole("button", { name: "我知道了" }).click();
  await expect(page.getByText("已选 1 张", { exact: true })).toBeVisible();
  await expect(
    page.getByRole("checkbox", { name: "选择 安装步骤-2.png", exact: true }),
  ).toBeChecked();
  expect(state.uploads.some((image) => image.id === 1)).toBe(false);
});

test("长分类标题时图片归类弹窗完整显示保存按钮", async ({ page }) => {
  const state = await fixture(page);
  state.article.title =
    "深入理解 Linux I/O 多路复用：epoll 的工作原理与常见性能优化";
  await page.goto("/admin/media");
  await page
    .locator(".media-card")
    .filter({ hasText: "安装步骤-1.png" })
    .getByRole("button", { name: "归类", exact: true })
    .click();
  const dialog = page.getByRole("dialog", { name: "图片归类" });
  await expect(dialog.getByRole("combobox", { name: "归入分类" })).toHaveText(
    state.article.title,
  );
  const save = dialog.getByRole("button", { name: "保存分类" });
  for (const width of [1440, 375]) {
    await page.setViewportSize({ width, height: 740 });
    expect(await dialog.evaluate((el) => el.scrollWidth - el.clientWidth)).toBe(
      0,
    );
    const box = (await save.boundingBox())!;
    expect(box.x + box.width).toBeLessThanOrEqual(
      await dialog.evaluate((el) => el.getBoundingClientRect().right),
    );
  }
});

test("选图先进入队列，显示每个文件状态，重试失败项并随草稿归档", async ({
  page,
}) => {
  const state = await fixture(page);
  const first = Promise.withResolvers<void>();
  const second = Promise.withResolvers<void>();
  state.waitForUpload = (name) =>
    name === "first.png"
      ? first.promise
      : name === "retry.png"
        ? second.promise
        : undefined;
  await page.goto("/admin/contents/new");
  await page.getByLabel("标题", { exact: true }).fill("新文章批量配图");
  await page.getByRole("button", { name: "插入图片" }).click();
  const picker = page.getByRole("dialog", { name: "选择图片", exact: true });
  await expect(picker.getByRole("combobox", { name: "图片分类" })).toHaveText(
    "未归类",
  );
  await picker.getByRole("button", { name: "上传队列", exact: true }).click();
  const input = picker.getByLabel("选择图片文件");
  const file = (name: string) => ({
    name,
    mimeType: "image/png",
    buffer: Buffer.from("fixture"),
  });
  await input.setInputFiles(file("first.png"));
  await expect(picker.getByText("继续选择", { exact: true })).toBeVisible();
  await input.setInputFiles([
    file("retry.png"),
    file("third.png"),
    file("remove.png"),
  ]);
  await picker.getByRole("button", { name: "移除队列中的 remove.png" }).click();
  await expect(picker.getByText("等待上传", { exact: true })).toHaveCount(3);
  expect(state.attempts).toEqual([]);
  try {
    await picker.getByRole("button", { name: "开始上传", exact: true }).click();
    await expect(
      picker.getByRole("progressbar", { name: "上传 first.png" }),
    ).toBeVisible();
    await expect(
      picker.getByRole("progressbar", { name: "上传 retry.png" }),
    ).toBeVisible();
    await expect
      .poll(() => state.attempts.map(({ name }) => name).sort())
      .toEqual(["first.png", "retry.png"]);
    await expect(picker.getByText("等待上传", { exact: true })).toHaveCount(1);
    await expect(
      picker.getByRole("button", { name: "关闭图片选择" }),
    ).toBeDisabled();
    await picker.screenshot({ path: "../.local/media-upload-queue.png" });
    second.resolve();
    await expect(
      picker.getByRole("button", { name: "使用 third.png" }),
    ).toBeVisible();
    await expect(
      picker.getByRole("progressbar", { name: "上传 first.png" }),
    ).toBeVisible();
  } finally {
    first.resolve();
    second.resolve();
  }
  await expect(picker.getByText("上传完成", { exact: true })).toHaveCount(2);
  await expect(picker.getByText("图片暂时无法保存")).toBeVisible();
  await picker.getByRole("button", { name: "重试失败项" }).click();
  await expect(picker.getByText("上传完成", { exact: true })).toHaveCount(3);
  expect(state.attempts.map((attempt) => attempt.name).sort()).toEqual([
    "first.png",
    "retry.png",
    "retry.png",
    "third.png",
  ]);
  const retries = state.attempts.filter(({ name }) => name === "retry.png");
  expect(retries[0]!.key).toMatch(/^[0-9a-f]{32}$/);
  expect(retries[1]!.key).toBe(retries[0]!.key);
  await picker.getByRole("button", { name: "关闭图片选择" }).click();
  await expect(
    page.getByLabel("Markdown 正文").locator(".cm-placeholder"),
  ).toBeVisible();
  await page.getByRole("button", { name: "保存草稿" }).click();
  await expect(page).toHaveURL(/\/admin\/contents\/42$/);
  expect(state.claimed).toEqual(
    ["first.png", "third.png", "retry.png"].map(
      (name) => state.uploads.find((image) => image.original_name === name)!.id,
    ),
  );
});

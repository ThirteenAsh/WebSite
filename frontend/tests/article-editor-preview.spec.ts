import { expect, test, type Page } from "@playwright/test";
import { blankContent, type Content } from "../src/lib/types";

async function fixture(page: Page) {
  const state = {
    article: {
      ...blankContent("article"),
      id: 42,
      article_code: "aG5km_Dq8Lx3-9Fp2",
      title: "文章预览验收",
      body: "## 预览标题\n\n**加粗文字**\n\n| 项目 | 状态 |\n| --- | --- |\n| 预览 | 正常 |\n\n<script>window.unsafe = true</script>",
      images: ["/avatar.jpg"],
    } as Content,
    saved: [] as Content[],
    errors: [] as string[],
  };
  page.on("pageerror", (error) => state.errors.push(error.message));
  await page.route("**/api/admin/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith("/me"))
      return route.fulfill({
        json: { username: "tester", csrf_token: "fixture" },
      });
    if (path === "/api/admin/contents") {
      const params = new URL(route.request().url()).searchParams;
      const items = [state.article].filter(
        (article) =>
          article.status === params.get("status") &&
          (article.status === "draft" ||
            params.get("hidden") === (article.hidden ? "1" : "0")),
      );
      return route.fulfill({
        json: { items, total: items.length, page: 1, pages: items.length },
      });
    }
    if (path === "/api/admin/contents/42") {
      if (route.request().method() === "PUT") {
        state.article = route.request().postDataJSON();
        state.saved.push(state.article);
        return route.fulfill({ json: { id: 42 } });
      }
      return route.fulfill({ json: state.article });
    }
    if (path === "/api/admin/contents/7")
      return route.fulfill({
        json: { ...blankContent("project"), id: 7, title: "作品" },
      });
    return route.fulfill({ json: { items: [], total: 0, page: 1, pages: 0 } });
  });
  return state;
}

test("后台和发布页渲染 HTML、Mermaid，切换主题和保存保留源码", async ({
  page,
}) => {
  const state = await fixture(page);
  const source =
    state.article.body +
    "\n\n```js\nconst answer = 42;\n```" +
    "\n\n<details><summary>详情</summary><mark>标记</mark></details>\n\n```mermaid\nflowchart TD\n A --> B\n```";
  state.article.body = source;
  await page.route("**/api/contents/aG5km_Dq8Lx3-9Fp2", (route) =>
    route.fulfill({ json: state.article }),
  );
  await page.route("**/api/site", (route) =>
    route.fulfill({ json: { settings: null, counts: {} } }),
  );
  await page.route("**/api/visitor", (route) =>
    route.fulfill({ json: { ok: true } }),
  );
  await page.route("**/api/contents/*/view", (route) =>
    route.fulfill({ json: { view_count: 1 } }),
  );
  await page.goto("/admin/contents/42");
  const preview = page.locator(".md-editor-preview");
  for (const mode of ["edit", "published"]) {
    await expect(
      preview.locator("details summary:not(.md-editor-code-head)"),
    ).toHaveText("详情");
    await expect(preview.locator("script")).toHaveCount(0);
    await expect(preview.locator("table")).toBeVisible();
    await expect(
      preview.locator(".md-editor-mermaid svg.mermaid"),
    ).toBeVisible();
    if (mode === "edit") {
      await page.getByLabel("正文主题").selectOption("github");
      await expect(
        page.getByText("有未保存的修改", { exact: false }),
      ).toBeVisible();
      await page.getByLabel("代码主题").selectOption("atom");
      await expect(preview.locator(".hljs-keyword")).toHaveCSS(
        "color",
        "rgb(166, 38, 164)",
      );
      await page.getByLabel("编辑器明暗").selectOption("dark");
      await expect(preview).toHaveClass(/github-theme/);
      await expect(
        preview.locator(".md-editor-mermaid svg.mermaid"),
      ).toBeVisible();
      const editor = page.getByLabel("Markdown 正文");
      await editor.press("Control+End");
      await editor.press("Enter");
      await editor.press("Enter");
      await page.keyboard.insertText("图后补充");
      await expect(preview).toContainText("图后补充");
      await expect(preview.locator("svg.mermaid")).toBeVisible();
      await editor.press("Control+s");
      await expect.poll(() => state.saved.length).toBe(1);
      await page.getByRole("button", { name: "发布内容" }).click();
      await expect.poll(() => state.saved.length).toBe(2);
      expect(state.saved.map((item) => [item.status, item.body])).toEqual([
        ["draft", source + "\n\n图后补充"],
        ["published", source + "\n\n图后补充"],
      ]);
      for (const article of state.saved) {
        expect(article.preview_theme).toBe("github");
        expect(article.code_theme).toBe("atom");
      }
      await page.evaluate(() => localStorage.clear());
      await page.reload();
      await expect(page.getByLabel("代码主题")).toHaveValue("atom");
      await expect(page.getByLabel("正文主题")).toHaveValue("github");
      await expect(page.getByLabel("编辑器明暗")).toHaveValue("light");
      await page.goto("/articles/aG5km_Dq8Lx3-9Fp2");
      await expect(preview).toHaveClass(/github-theme/);
      await expect(preview.locator(".hljs-keyword")).toHaveCSS(
        "color",
        "rgb(166, 38, 164)",
      );
    }
  }
  await page.goto("/admin/contents/new");
  await expect(page.getByLabel("正文主题")).toHaveValue("default");
  await expect(page.getByLabel("代码主题")).toHaveValue("github");
  expect(state.errors).toEqual([]);
});

test("中文标点后紧接汉字时，文章详情和编辑预览都能正确加粗", async ({
  page,
}) => {
  const state = await fixture(page);
  const paragraph =
    "`.minecraft`文件夹内部是 Minecraft 本体，与它同级的启动器会寻找并启动它，所以，不要再问**为什么打开另一个启动器，游戏不见了！**因此**不要把启动器本体放在桌面！！**你可以在D盘或者合适的地方新建文件夹，然后把启动器丢进去，只要同级有该文件夹，你的游戏启动器会自动识别到游戏。";
  const literal = "前文**示例！**后文";
  state.article.body = `${paragraph}\n\n\`${literal}\`\n\n\`\`\`md\n${literal}\n\`\`\``;
  state.article.status = "published";
  await page.route("**/api/site", (route) =>
    route.fulfill({
      json: { settings: null, counts: { projects: 0, writings: 1 } },
    }),
  );
  await page.route("**/api/visitor", (route) =>
    route.fulfill({ json: { ok: true } }),
  );
  await page.route("**/api/contents/aG5km_Dq8Lx3-9Fp2", (route) =>
    route.fulfill({ json: state.article }),
  );
  await page.route("**/api/contents/aG5km_Dq8Lx3-9Fp2/view", (route) =>
    route.fulfill({ json: { view_count: 1 } }),
  );

  await page.goto("/articles/aG5km_Dq8Lx3-9Fp2");
  const articleBody = page.locator(".detail-body .article-body");
  const expected = [
    "为什么打开另一个启动器，游戏不见了！",
    "不要把启动器本体放在桌面！！",
  ];
  await expect(articleBody.locator("strong")).toHaveText(expected);
  await expect(articleBody.locator("p").first()).toHaveText(
    paragraph.replace(/`|\*\*/g, ""),
  );
  await expect(articleBody.locator("code")).toHaveText([
    ".minecraft",
    literal,
    literal,
  ]);

  await page.goto("/admin/contents/42");
  await expect(page.locator(".md-editor-preview strong")).toHaveText(expected);
  expect(state.errors).toEqual([]);
});

test("新文章打开不触发修改提醒，作品编辑仍保持并排", async ({ page }) => {
  const state = await fixture(page);
  await page.goto("/admin/contents/new");
  await expect(page.getByLabel("Markdown 正文")).toBeVisible();
  await page.getByRole("button", { name: "返回上一页", exact: true }).click();
  await expect(page).toHaveURL(/\/admin\/contents$/);
  await expect(page.getByRole("alertdialog")).toHaveCount(0);
  await page.goto("/admin/contents/42");
  await page
    .getByRole("textbox", { name: "Markdown 正文", exact: true })
    .fill("未保存的正文");

  await page.getByRole("button", { name: "返回上一页", exact: true }).click();
  await page.getByRole("button", { name: "继续编辑", exact: true }).click();

  await expect(page.locator(".md-editor-preview")).toContainText(
    "未保存的正文",
  );
  await page.getByRole("button", { name: "返回上一页", exact: true }).click();
  await page
    .getByRole("button", { name: "放弃修改并离开", exact: true })
    .click();
  await page.goto("/admin/projects/7");
  await expect(
    page.getByRole("textbox", { name: "Markdown 正文", exact: true }),
  ).toBeVisible();
  await expect(page.locator(".editor-preview")).toBeVisible();
  await expect(page.locator(".article-composer")).toHaveCount(0);
  expect(state.errors).toEqual([]);
});

test("从图片库选图或本机上传后保留正文中间的光标", async ({ page }) => {
  const state = await fixture(page);
  state.article.body = "前文后文";
  await page.route("**/api/admin/uploads/groups", (route) =>
    route.fulfill({ json: [state.article] }),
  );
  await page.route("**/api/admin/uploads?*", (route) =>
    route.fulfill({
      json: {
        items: [{ id: 1, url: "/avatar.jpg", original_name: "示例图片" }],
        total: 1,
        page: 1,
        pages: 1,
      },
    }),
  );
  await page.route("**/api/admin/uploads", (route) => {
    expect(route.request().postData()).toMatch(/name="content_id"\r\n\r\n42/);
    return route.fulfill({ json: { id: 2, url: "/beian-police.png" } });
  });
  await page.goto("/admin/contents/42");
  const source = page.getByRole("textbox", { name: "Markdown 正文" });
  const insertImage = page.getByRole("button", {
    name: "插入图片",
    exact: true,
  });
  await source.press("Control+Home");
  await source.press("ArrowRight");
  await source.press("ArrowRight");
  let body = state.article.body;
  let cursor = 2;
  const dialog = page.getByRole("dialog", { name: "选择图片" });
  for (const { url, choose } of [
    {
      url: "/avatar.jpg",
      choose: () =>
        dialog
          .getByRole("button", { name: "使用 示例图片", exact: true })
          .click(),
    },
    {
      url: "/beian-police.png",
      choose: async () => {
        await dialog
          .getByRole("button", { name: "上传队列", exact: true })
          .click();
        await dialog
          .getByLabel("选择图片文件")
          .setInputFiles("public/beian-police.png");
        await dialog
          .getByRole("button", { name: "开始上传", exact: true })
          .click();
        await dialog
          .getByRole("button", { name: "使用 beian-police.png", exact: true })
          .click();
      },
    },
  ]) {
    await insertImage.click();
    await choose();
    await expect(dialog).toBeHidden();
    const image = `\n![图片](${url})\n`;
    body = body.slice(0, cursor) + image + body.slice(cursor);
    cursor += image.length;
    await expect(source).toBeFocused();
    await source.press("Control+s");
    await expect.poll(() => state.article.body).toBe(body);
  }
  expect(state.errors).toEqual([]);
});

test("图片只调整选中项，拖拽后保存并在发布页恢复宽度和对齐", async ({
  page,
}) => {
  const state = await fixture(page);
  const first = "![重复](/avatar.jpg)";
  const prefix = "`" + first + "`\n\n" + first + "\n\n";
  state.article.body = prefix + first + "\n**下一行**";
  await page.route("**/api/contents/aG5km_Dq8Lx3-9Fp2", (route) =>
    route.fulfill({ json: state.article }),
  );
  await page.route("**/api/site", (route) =>
    route.fulfill({ json: { settings: null, counts: {} } }),
  );
  await page.route("**/api/visitor", (route) =>
    route.fulfill({ json: { ok: true } }),
  );
  await page.route("**/api/contents/*/view", (route) =>
    route.fulfill({ json: { view_count: 1 } }),
  );
  await page.goto("/admin/contents/42");
  const preview = page.locator(".md-editor-preview");
  const photo = preview.locator("img").nth(1);
  await photo.click();
  const bar = page.getByRole("group", { name: "图片布局" });
  await bar.getByText("50%", { exact: true }).first().click();
  await expect(photo).toHaveAttribute("width", "50%");
  await bar.getByText("右对齐").click();
  await expect(photo).toHaveAttribute("data-align", "right");
  await expect(preview.locator("strong")).toHaveText("下一行");
  const handle = page.getByRole("button", { name: "拖动左下角缩放" });
  await handle.hover();
  const box = (await handle.boundingBox())!;
  await page.mouse.down();
  await page.mouse.move(box.x - 35, box.y + 40, { steps: 5 });
  await page.mouse.up();
  await expect(photo).toHaveAttribute("width", /^[6-8]\d%$/);
  const width = await photo.getAttribute("width");
  await page.getByRole("button", { name: "发布内容" }).click();
  await expect.poll(() => state.saved.length).toBe(1);
  expect(state.article.body).toBe(
    prefix +
      '<img src="/avatar.jpg" alt="重复" width="' +
      width +
      '" data-align="right">\n**下一行**',
  );
  await page.reload();
  await expect(photo).toHaveAttribute("width", width!);
  await photo.click();
  await bar.getByText("左对齐").click();
  await expect(photo).toHaveAttribute("data-align", "left");
  await bar.getByText("居中").click();
  await expect(photo).toHaveAttribute("data-align", "center");
  await page.goto("/articles/aG5km_Dq8Lx3-9Fp2");
  await expect(photo).toHaveAttribute("width", width!);
  await expect(photo).toHaveCSS("margin-right", "0px");
  expect(
    await photo.evaluate((img) => parseFloat(getComputedStyle(img).marginLeft)),
  ).toBeGreaterThan(0);
  await photo.click();
  await expect(page.getByRole("dialog", { name: "图片预览" })).toBeVisible();
  expect(state.errors).toEqual([]);
});

test("隐藏文章后从编辑页返回原搜索结果，可取消隐藏", async ({ page }) => {
  const state = await fixture(page);
  state.article.status = "published";
  await page.goto("/admin/contents?q=42");
  await page.getByRole("button", { name: "隐藏", exact: true }).click();
  await expect(page.locator(".empty-panel")).toBeVisible();
  expect(state.article.hidden).toBe(true);
  const hiddenTab = page.getByRole("link", { name: "已隐藏", exact: true });
  await hiddenTab.click();
  await expect(hiddenTab).toHaveAttribute("aria-current", "page");
  await expect(page.locator(".record-status")).toHaveText("已隐藏");
  await page.getByRole("link", { name: "编辑", exact: true }).click();
  await expect(page.getByRole("checkbox", { name: /隐藏文章/ })).toBeChecked();
  await page.getByRole("button", { name: "返回上一页" }).click();
  await expect(page).toHaveURL(/\/admin\/contents\?q=42&status=hidden$/);
  await page.getByRole("button", { name: "取消隐藏" }).click();
  await expect(page.locator(".empty-panel")).toBeVisible();
  expect(state.article.hidden).toBe(false);
  await page.getByRole("link", { name: "已发布", exact: true }).click();
  await expect(page.locator(".record-status")).toHaveText("已发布");
});

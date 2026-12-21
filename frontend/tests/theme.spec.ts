import { expect, test } from "@playwright/test";

test("深色模式仅提亮简介入口文字，页面整体保持原色", async ({ page }) => {
  await page.route("**/api/**", (route) =>
    route.fulfill({
      json: route.request().url().endsWith("/api/site")
        ? { settings: { name: "ThirteenAsh", skills: [] }, counts: {} }
        : { items: [], total: 0, page: 1, pages: 0 },
    }),
  );
  await page.goto("/");
  const root = page.locator("html");
  const label = page.locator(".intro-copy .letter-trigger span");
  await page.getByRole("button", { name: "切换为深色模式" }).click();
  await expect(root).toHaveAttribute("data-theme", "dark");
  await expect(root).toHaveCSS("filter", "none");
  await expect(label).toHaveCSS("filter", "brightness(1.65)");

  await page.reload();
  await expect(label).toHaveCSS("filter", "brightness(1.65)");
  await expect(root).toHaveCSS("filter", "none");
  await page.getByRole("button", { name: "切换为浅色模式" }).click();
  await expect(label).toHaveCSS("filter", "none");
  await expect(root).toHaveCSS("filter", "none");
});

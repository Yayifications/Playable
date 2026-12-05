import { expect, test } from "@playwright/test";

async function openFirstGame(page: import("@playwright/test").Page) {
  await page.goto("/");
  await page.getByLabel("Search by game title").fill("zelda");
  const firstGame = page.locator(".search-suggestions a").first();
  await expect(firstGame).toBeVisible();
  await firstGame.click();
  await expect(page).toHaveURL(/\/games\/[0-9a-f-]{36}$/);
}

test("the real catalog autocompletes a game search", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText("No account needed", { exact: true })).toBeVisible();
  await expect(page.locator(".game-grid")).toHaveCount(0);
  await page.getByLabel("Search by game title").fill("zelda");
  const suggestion = page.locator(".search-suggestions a").first();
  await expect(suggestion).toContainText("The Legend of Zelda");
  await expect(suggestion.locator("img")).toBeVisible();
  await suggestion.click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText("The Legend of Zelda");
});

test("the home dashboard exposes four linked binary-verdict rankings", async ({ page }) => {
  await page.goto("/");

  const dashboard = page.getByRole("region", { name: "What people are playing" });
  await expect(dashboard.getByRole("heading", { name: "Recently interacted" })).toBeVisible();
  await expect(dashboard.getByRole("heading", { name: "Top 10 Playable" })).toBeVisible();
  await expect(dashboard.getByRole("heading", { name: "Top 10 Unplayable" })).toBeVisible();

  const monthly = dashboard.getByRole("article").filter({ hasText: "Most interacted this month" });
  await expect(monthly.getByRole("columnheader", { name: "Verdict" })).toBeVisible();
  await expect(monthly.getByRole("link", { name: /Playable|Unplayable|No verdict/ }).first()).toBeVisible();
  await expect(monthly.getByRole("link").first()).toHaveAttribute("href", /\/games\/[0-9a-f-]{36}$/);
});

test("advanced search combines catalog filters and keeps them in the URL", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Advanced search" })).toHaveClass(/advanced-search-button/);
  await page.getByRole("link", { name: "Advanced search" }).click();
  await expect(page).toHaveURL(/\/search$/);

  await page.getByLabel("Search everything").fill("Zelda");
  await page.getByLabel("PC (Microsoft Windows)", { exact: true }).check();

  await expect(page).toHaveURL(/q=Zelda/);
  await expect(page).toHaveURL(/platform=[0-9a-f-]{36}/);
  await expect(page.locator(".search-result-card").first()).toBeVisible();
  await expect(page.locator(".search-result-card").first()).toHaveAttribute("href", /\/games\/[0-9a-f-]{36}$/);
});

test("a recommendation remains selected after reloading the game", async ({ page }) => {
  await openFirstGame(page);

  const playable = page.getByRole("button", { name: "Playable I recommend it" });
  await playable.click();

  await expect(page.getByText("Saved. This is your active choice.")).toBeVisible();
  await expect(playable).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator(".community-verdict strong")).toHaveText("Playable");

  await page.reload();

  await expect(page.getByRole("button", { name: "Playable I recommend it" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await expect(page.getByText("Your choice is saved.")).toBeVisible();
});

test("an anonymous player can propose and change a mechanic vote", async ({ page }) => {
  const proposalName = `E2E ${Date.now()}`;
  await openFirstGame(page);

  await expect(page.getByLabel("Suggest a mechanic")).not.toBeVisible();
  await page.getByRole("button", { name: "Manage mechanics" }).click();
  await page.getByLabel("Suggest a mechanic").fill(proposalName);
  await page.getByRole("button", { name: "Add" }).click();

  await expect(page.getByText(/Your support is included/)).toBeVisible();
  await expect(page.getByText(proposalName, { exact: true })).toBeVisible();
  const proposalVote = page.getByLabel(`Your vote for proposed mechanic ${proposalName}`);
  await expect(proposalVote).toHaveValue("support");
  await proposalVote.selectOption("neutral");
  await expect(proposalVote).toHaveValue("neutral");
  await proposalVote.selectOption("oppose");
  await expect(proposalVote).not.toBeVisible();
  await expect(page.getByText(/closed by community feedback/)).toBeVisible();

});

test("a player can preview and download social verdict cards", async ({ page }) => {
  await openFirstGame(page);
  const gameName = (await page.getByRole("heading", { level: 1 }).textContent()) ?? "game";

  await expect(page.locator('meta[property="og:image"]')).toHaveAttribute(
    "content",
    /share-card\?format=og$/,
  );

  const squarePreview = page.getByAltText(`square share card for ${gameName}`);
  await expect(squarePreview).toBeVisible();
  await expect.poll(() => squarePreview.evaluate((image: HTMLImageElement) => image.naturalWidth)).toBe(1080);
  await expect.poll(() => squarePreview.evaluate((image: HTMLImageElement) => image.naturalHeight)).toBe(1080);

  await page.getByRole("button", { name: /Vertical/ }).click();
  const verticalPreview = page.getByAltText(`vertical share card for ${gameName}`);
  await expect.poll(() => verticalPreview.evaluate((image: HTMLImageElement) => image.naturalWidth)).toBe(1080);
  await expect.poll(() => verticalPreview.evaluate((image: HTMLImageElement) => image.naturalHeight)).toBe(1920);

  const downloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Download image" }).click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toMatch(/-vertical\.png$/);

  await page.setViewportSize({ width: 390, height: 844 });
  await expect(verticalPreview).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
});

test("game images open in a responsive gallery", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await openFirstGame(page);

  const screenshot = page.getByRole("button", {
    name: /Open .* gameplay screenshot 1/,
  });
  await screenshot.click();

  const viewer = page.getByRole("dialog", { name: /image viewer/ });
  await expect(viewer).toBeVisible();
  await expect(page.getByRole("button", { name: "Next" })).not.toBeVisible();
  await expect(page.getByRole("button", { name: "Previous" })).not.toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);

  const frameBounds = await viewer.locator(".lightbox-image-frame").boundingBox();
  expect(frameBounds).not.toBeNull();
  expect(frameBounds!.height).toBeGreaterThan(400);

  const caption = viewer.locator(".lightbox-caption span");
  const initialCaption = await caption.textContent();
  const stage = viewer.locator(".lightbox-stage");
  await stage.evaluate((element) => {
    const start = new Touch({
      identifier: 1,
      target: element,
      clientX: 320,
      clientY: 300,
    });
    const end = new Touch({
      identifier: 1,
      target: element,
      clientX: 40,
      clientY: 300,
    });
    element.dispatchEvent(
      new TouchEvent("touchstart", { bubbles: true, touches: [start] }),
    );
    element.dispatchEvent(
      new TouchEvent("touchend", { bubbles: true, changedTouches: [end] }),
    );
  });
  await expect(caption).not.toHaveText(initialCaption ?? "");

  await page.setViewportSize({ width: 844, height: 390 });
  await expect(page.getByRole("button", { name: "Next" })).not.toBeVisible();
  await expect(page.getByRole("button", { name: "Previous" })).not.toBeVisible();
  const landscapeFrameBounds = await viewer
    .locator(".lightbox-image-frame")
    .boundingBox();
  expect(landscapeFrameBounds).not.toBeNull();
  expect(landscapeFrameBounds!.width).toBeGreaterThan(800);
  expect(landscapeFrameBounds!.height).toBeGreaterThan(300);

  await page.getByRole("button", { name: "Close image viewer" }).click();
  await expect(viewer).not.toBeVisible();
});

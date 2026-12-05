import { defineConfig, devices } from "@playwright/test";

const braveExecutablePath =
  process.env.BRAVE_EXECUTABLE_PATH ??
  "C:\\Program Files\\BraveSoftware\\Brave-Browser\\Application\\brave.exe";

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  retries: 0,
  reporter: "list",
  use: {
    baseURL: process.env.PLAYABLE_BASE_URL ?? "http://localhost:3000",
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
  },
  projects: [
    {
      name: "desktop-brave",
      use: {
        ...devices["Desktop Chrome"],
        launchOptions: { executablePath: braveExecutablePath },
      },
    },
  ],
});

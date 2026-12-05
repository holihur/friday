import { test, expect } from "@playwright/test"

test("sign in, open My work and notifications", async ({ page }) => {
  await page.goto("/login")
  await page.locator("#email").fill("admin@friday.dev")
  await page.locator("#password").fill("friday123")
  await page.getByRole("button", { name: /sign in/i }).click()

  await expect(page).not.toHaveURL(/\/login/, { timeout: 15_000 })
  await expect(page.getByRole("heading", { name: /good (morning|afternoon|evening)/i })).toBeVisible()

  await page.locator('a[href="/my-work"]').first().click()
  await expect(page.getByRole("heading", { name: "My work", level: 1 })).toBeVisible()

  await page.getByRole("button", { name: "Notifications" }).click()
  await expect(page.getByText(/notifications/i).first()).toBeVisible()
})

test("board admin can open the AI audit sheet", async ({ page }) => {
  await page.goto("/login")
  await page.locator("#email").fill("admin@friday.dev")
  await page.locator("#password").fill("friday123")
  await page.getByRole("button", { name: /sign in/i }).click()
  await expect(page).not.toHaveURL(/\/login/, { timeout: 15_000 })

  await page.locator('a[href^="/boards/"]').first().click()
  await expect(page).toHaveURL(/\/boards\//)
  await page.getByRole("button", { name: "Board actions" }).click()
  await page.getByRole("menuitem", { name: "AI audit" }).click()
  await expect(page.getByRole("heading", { name: "AI audit" }).last()).toBeVisible()
  await expect(page.getByText(/no agent conversations yet/i)).toBeVisible()
})

import { test, expect } from '@playwright/test';

test('user can sign up', async ({ page }) => {
  await page.goto('/signup');
  await page.fill('input[placeholder="Name"]', 'Test User');
  await page.fill('input[placeholder="Email"]', 'test@example.com');
  await page.fill('input[placeholder="Password"]', 'password123');
  await page.fill('input[placeholder="Confirm Password"]', 'password123');
  await page.click('button[type="submit"]');
  await expect(page).toHaveURL('/login');
});
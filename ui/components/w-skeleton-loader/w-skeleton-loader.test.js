import { expect, test } from '../../vendor/duvay/sdk/testing.js';

test('w-skeleton-loader is a w-skeleton under its own name', async ({ mount, page }) => {
  await mount('<w-skeleton-loader type="avatar"></w-skeleton-loader>');
  const alias = await page.locator('w-skeleton-loader').evaluate((element) => element instanceof customElements.get('w-skeleton'));
  expect(alias).toBe(true);
});

test('it draws three list rows with avatars for list-item-avatar-two-line@3', async ({ mount, page }) => {
  await mount('<w-skeleton-loader type="list-item-avatar-two-line@3"></w-skeleton-loader>');
  await expect(page.locator('w-skeleton-loader .w-skeleton-list-item')).toHaveCount(3);
  await expect(page.locator('w-skeleton-loader .w-skeleton-avatar')).toHaveCount(3);
  await expect(page.locator('w-skeleton-loader .w-skeleton-text')).toHaveCount(6);
});

test('it draws a subtitle and then avatar rows from a comma list', async ({ mount, page }) => {
  await mount('<w-skeleton-loader type="subtitle, list-item-avatar@2"></w-skeleton-loader>');
  await expect(page.locator('w-skeleton-loader .w-skeleton-subtitle')).toHaveCount(1);
  await expect(page.locator('w-skeleton-loader .w-skeleton-list-item')).toHaveCount(2);
});

test('its bones are hidden from screen readers and it adds no live region', async ({ mount, page }) => {
  await mount('<w-skeleton-loader type="list-item@3" loading-text="Loading search results"></w-skeleton-loader>');
  await expect(page.locator('w-skeleton-loader .w-skeleton-loader')).toHaveAttribute('aria-hidden', 'true');
  await expect(page.locator('w-skeleton-loader [role="status"], w-skeleton-loader [aria-live]')).toHaveCount(0);
});

test('announce adds one polite status that says the loading text', async ({ mount, page }) => {
  await mount('<w-skeleton-loader type="button" announce loading-text="Checking 2-step sign-in"></w-skeleton-loader>');
  await expect(page.getByRole('status')).toHaveText('Checking 2-step sign-in');
});

test('slotted content shows until loading is set', async ({ mount, page }) => {
  await mount('<w-skeleton-loader type="text"><p>Loaded</p></w-skeleton-loader>');
  await expect(page.locator('w-skeleton-loader p')).toHaveText('Loaded');
  await page.locator('w-skeleton-loader').evaluate((element) => element.setAttribute('loading', ''));
  await expect(page.locator('w-skeleton-loader .w-skeleton-text')).toHaveCount(1);
});

test('width and height set the size of the loader', async ({ mount, page }) => {
  await mount('<w-skeleton-loader type="block" width="200" height="40px"></w-skeleton-loader>');
  const box = await page.locator('w-skeleton-loader .w-skeleton-loader').boundingBox();
  expect(box.width).toBe(200);
  expect(box.height).toBe(40);
});

test('w-skeleton-loader passes WCAG A/AA', async ({ mount, accessibilityErrors }) => {
  await mount('<w-skeleton-loader type="list-item-avatar-two-line@3" announce></w-skeleton-loader>');
  expect(await accessibilityErrors()).toEqual([]);
});

test('a new type replaces the old bones when the attribute changes', async ({ mount, page }) => {
  await mount('<w-skeleton-loader type="text@2"></w-skeleton-loader>');
  await page.locator('w-skeleton-loader').evaluate((element) => element.setAttribute('type', 'avatar'));
  await expect(page.locator('w-skeleton-loader .w-skeleton-avatar')).toHaveCount(1);
  await expect(page.locator('w-skeleton-loader .w-skeleton-text')).toHaveCount(0);
});

test('content inside a loading skeleton shows once loading ends', async ({ mount, page }) => {
  await mount('<w-skeleton-loader loading type="text"><p>Real content</p></w-skeleton-loader>');
  await expect(page.locator('w-skeleton-loader p')).toHaveCount(0);
  await page.locator('w-skeleton-loader').evaluate((element) => element.removeAttribute('loading'));
  await expect(page.locator('w-skeleton-loader p')).toHaveText('Real content');
  await expect(page.locator('w-skeleton-loader .w-skeleton-loader')).toHaveCount(0);
});

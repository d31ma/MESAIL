import { expect, readEvents, recordEvents, test } from '../../vendor/duvay/sdk/testing.js';

test('w-empty shows its title as a level 2 heading and its text', async ({ mount, page }) => {
  await mount('<w-empty title="No mail" text="New mail shows here."></w-empty>');
  await expect(page.getByRole('heading', { level: 2, name: 'No mail' })).toHaveCount(1);
  await expect(page.locator('w-empty .w-empty-subtitle')).toHaveText('New mail shows here.');
});

test('w-empty keeps hostile title and text as plain text', async ({ mount, page }) => {
  await mount('<w-empty title="&lt;img src=x onerror=1&gt;" text="&lt;b&gt;bold&lt;/b&gt;"></w-empty>');
  await expect(page.locator('w-empty .w-empty-title')).toHaveText('<img src=x onerror=1>');
  await expect(page.locator('w-empty .w-empty-subtitle')).toHaveText('<b>bold</b>');
  await expect(page.locator('w-empty img, w-empty b')).toHaveCount(0);
});

test('Enter and Space on the action button send click:action', async ({ mount, page }) => {
  await mount('<w-empty title="No mail" action-text="Refresh"></w-empty>');
  await recordEvents(page, 'w-empty', ['click:action']);
  await page.getByRole('button', { name: 'Refresh' }).press('Enter');
  await page.getByRole('button', { name: 'Refresh' }).press('Space');
  expect(await readEvents(page, 'w-empty')).toEqual([
    { type: 'click:action', detail: { value: true } },
    { type: 'click:action', detail: { value: true } },
  ]);
});

test('Tab reaches the action button', async ({ mount, page }) => {
  await mount('<w-empty title="No mail" action-text="Refresh"></w-empty>');
  await page.keyboard.press('Tab');
  await expect(page.getByRole('button', { name: 'Refresh' })).toBeFocused();
});

test('w-empty without a title or text draws only its decorative media', async ({ mount, page }) => {
  await mount('<w-empty></w-empty>');
  await expect(page.locator('w-empty .w-empty-media')).toHaveAttribute('aria-hidden', 'true');
  await expect(page.locator('w-empty .w-empty-content, w-empty .w-empty-actions')).toHaveCount(0);
});

test('a new title replaces the old one when the attribute changes', async ({ mount, page }) => {
  test.fail(true, 'DuVay bug: a redraw puts the old drawing into a slot, so the old title stays (found 2026-11-28 in ee803f8)');
  await mount('<w-empty title="Old title"></w-empty>');
  await page.locator('w-empty').evaluate((element) => element.setAttribute('title', 'New title'));
  await expect(page.getByRole('heading', { name: 'New title' })).toHaveCount(1);
  await expect(page.getByRole('heading', { name: 'Old title' })).toHaveCount(0);
});

test('slotted actions are shown in the actions area', async ({ mount, page }) => {
  await mount('<w-empty title="No mail"><button slot="actions" type="button">Try again</button></w-empty>');
  await expect(page.locator('w-empty .w-empty-actions button')).toHaveText('Try again');
});

test('w-empty with an action passes WCAG A/AA', async ({ mount, accessibilityErrors }) => {
  await mount('<w-empty title="No mail" text="New mail shows here." action-text="Refresh"></w-empty>');
  expect(await accessibilityErrors()).toEqual([]);
});

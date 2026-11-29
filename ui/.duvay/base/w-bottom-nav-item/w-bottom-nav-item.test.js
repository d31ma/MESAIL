import { expect, test } from '../../vendor/duvay/sdk/testing.js';

test('w-bottom-nav-item renders and has no accessibility errors', async ({ mount, page, accessibilityErrors }) => {
  await mount('<w-bottom-nav-item label="Label" placeholder="Placeholder" title="Title" text="Text" value="1" aria-label="Accessible name" alt="Alt text">Body text</w-bottom-nav-item>');
  await expect(page.locator('w-bottom-nav-item')).toBeAttached();
  const ignore = ['aria-required-children', 'aria-required-parent'];
  expect(await accessibilityErrors({ ignore })).toEqual([]);
});

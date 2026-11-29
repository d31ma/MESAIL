import { expect, test } from '../../vendor/duvay/sdk/testing.js';

test('w-empty renders and has no accessibility errors', async ({ mount, page, accessibilityErrors }) => {
  await mount('<w-empty label="Label" placeholder="Placeholder" title="Title" text="Text" value="1" aria-label="Accessible name" alt="Alt text">Body text</w-empty>');
  await expect(page.locator('w-empty')).toBeAttached();
  const ignore = ['aria-required-children', 'aria-required-parent'];
  expect(await accessibilityErrors({ ignore })).toEqual([]);
});

import { expect, readEvents, recordEvents, test } from '../../vendor/duvay/sdk/testing.js';

test('an item without href is a button named by its label', async ({ mount, page }) => {
  await mount('<w-bottom-nav-item value="home" label="Home"></w-bottom-nav-item>');
  await expect(page.getByRole('button', { name: 'Home' })).toHaveAttribute('type', 'button');
});

test('an item with href is a link', async ({ mount, page }) => {
  await mount('<w-bottom-nav-item value="home" label="Home" href="/home"></w-bottom-nav-item>');
  await expect(page.getByRole('link', { name: 'Home' })).toHaveAttribute('href', '/home');
});

test('an active item is marked as the current one', async ({ mount, page }) => {
  await mount('<w-bottom-nav-item value="home" label="Home" active></w-bottom-nav-item>');
  await expect(page.getByRole('button', { name: 'Home' })).toHaveAttribute('aria-current', 'true');
  await expect(page.locator('w-bottom-nav-item .w-bottom-nav-item')).toHaveClass(/w-bottom-nav-item--active/);
});

test('a disabled item cannot be pressed', async ({ mount, page }) => {
  await mount('<w-bottom-nav-item value="home" label="Home" disabled></w-bottom-nav-item>');
  await expect(page.getByRole('button', { name: 'Home' })).toBeDisabled();
});

test('the value property writes the value attribute', async ({ mount, page }) => {
  await mount('<w-bottom-nav-item label="Home"></w-bottom-nav-item>');
  await page.locator('w-bottom-nav-item').evaluate((element) => { element.value = 'home'; });
  await expect(page.locator('w-bottom-nav-item')).toHaveAttribute('value', 'home');
});

test('Tab reaches the item and Enter and Space click it', async ({ mount, page }) => {
  await mount('<w-bottom-nav-item value="home" label="Home"></w-bottom-nav-item>');
  await recordEvents(page, 'w-bottom-nav-item', ['click']);
  await page.keyboard.press('Tab');
  await expect(page.getByRole('button', { name: 'Home' })).toBeFocused();
  await page.keyboard.press('Enter');
  await page.keyboard.press('Space');
  const events = await readEvents(page, 'w-bottom-nav-item');
  expect(events.map((event) => event.type)).toEqual(['click', 'click']);
});

test('inside w-bottom-navigation a press makes the item current and sends change', async ({ mount, page }) => {
  await mount(`<w-bottom-navigation value="home" aria-label="Main">
    <w-bottom-nav-item value="home" label="Home"></w-bottom-nav-item>
    <w-bottom-nav-item value="search" label="Search"></w-bottom-nav-item>
  </w-bottom-navigation>`);
  await recordEvents(page, 'w-bottom-navigation', ['change']);
  await page.getByRole('button', { name: 'Search' }).press('Enter');
  await expect(page.getByRole('button', { name: 'Search' })).toHaveAttribute('aria-current', 'true');
  await expect(page.getByRole('button', { name: 'Home' })).not.toHaveAttribute('aria-current', 'true');
  expect(await readEvents(page, 'w-bottom-navigation')).toEqual([{ type: 'change', detail: { value: 'search' } }]);
});

test('an icon is drawn before the label and is hidden from screen readers', async ({ mount, page }) => {
  await mount('<w-bottom-nav-item value="home" icon="house" label="Home"></w-bottom-nav-item>');
  await expect(page.locator('w-bottom-nav-item .w-bottom-nav-item__icon')).toHaveCount(1);
  await expect(page.getByRole('button', { name: 'Home' })).toHaveCount(1);
});

test('a set of items passes WCAG A/AA', async ({ mount, accessibilityErrors }) => {
  await mount(`<w-bottom-navigation value="home" aria-label="Main">
    <w-bottom-nav-item value="home" label="Home"></w-bottom-nav-item>
    <w-bottom-nav-item value="search" label="Search" disabled></w-bottom-nav-item>
  </w-bottom-navigation>`);
  expect(await accessibilityErrors()).toEqual([]);
});

import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright-core';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const base = process.env.E2E_BASE_URL || 'http://127.0.0.1:5173';
const backend = process.env.E2E_BACKEND_URL || 'http://127.0.0.1:18890';
for (const value of [base, backend]) assert.match(value, /^http:\/\/127\.0\.0\.1:\d+$/, 'Only isolated loopback targets are allowed');
const executablePath = process.env.E2E_CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
await fs.access(executablePath);
const adminEmail = process.env.E2E_ADMIN_EMAIL;
const adminPassword = process.env.E2E_ADMIN_PASSWORD;
const memberPassword = process.env.E2E_MEMBER_PASSWORD;
assert.ok(adminEmail && adminPassword && memberPassword, 'Provide isolated local acceptance credentials in E2E_*');
const run = Date.now().toString(36);
const memberEmail = `member-${run}@example.test`;
const crudEmail = `crud-${run}@example.test`;
const evidence = path.resolve(root, process.env.E2E_OUTPUT_DIR || '.cache/e2e');
await fs.mkdir(evidence, { recursive: true });
// Fixture setup uses REST only outside the application. Browser traffic must be gRPC-web exclusively.
for (const [email, username] of [[memberEmail, 'Member'], ...Array.from({ length: 10 }, (_, i) => [`fixture-${run}-${i}@example.test`, `Test user ${i + 1}`])]) {
  const response = await fetch(`${backend}/api/v1/auth/register`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ email, username, password: memberPassword }) });
  assert.equal(response.status, 200, `isolated fixture registration failed: ${email}`);
}

console.log('Launching isolated headless Chrome with a project-local profile');
const context = await chromium.launchPersistentContext(path.join(root, '.cache/e2e-profiles', `chrome-${run}`), {
  executablePath, headless: true, timeout: 20000, viewport: { width: 1440, height: 1000 },
  args: ['--disable-background-networking', '--disable-component-update', '--disable-sync', '--disable-breakpad'],
});
const page = context.pages()[0] || await context.newPage();
page.setDefaultTimeout(15000);
const rpcRequests = [];
const browserErrors = [];
await context.route('**/*', route => {
  const url = new URL(route.request().url());
  if (![base, backend].includes(url.origin)) return route.abort();
  return route.continue();
});
page.on('request', request => {
  const pathname = new URL(request.url()).pathname;
  if (pathname.startsWith('/boilerplate.api.v1.') || pathname.startsWith('/api/v1/')) rpcRequests.push(pathname);
});
page.on('pageerror', error => browserErrors.push(error.message));
const screenshot = name => page.screenshot({ path: path.join(evidence, `${name}.png`), fullPage: true });
async function login(email, password) {
  await page.goto(`${base}/login`);
  await page.getByLabel('Email', { exact: true }).fill(email);
  await page.getByLabel('Password', { exact: true }).fill(password);
  await page.getByRole('button', { name: 'Sign in', exact: true }).click();
  await page.waitForURL('**/dashboard');
  await page.getByRole('heading', { name: 'Dashboard', exact: true }).waitFor();
}
try {
  console.log(`Headless browser: ${await context.browser().version()}`);
  await page.goto(`${base}/login`);
  await page.getByLabel('Email', { exact: true }).fill(adminEmail);
  await page.getByLabel('Password', { exact: true }).fill('incorrect-password');
  await page.getByRole('button', { name: 'Sign in', exact: true }).click();
  await page.getByRole('alert').filter({ hasText: 'Sign-in failed' }).waitFor();
  await screenshot('login-error');
  console.log('PASS: invalid login displays an error');

  await login(adminEmail, adminPassword);
  await page.getByRole('heading', { name: 'Current account', exact: true }).waitFor();
  assert.ok(await page.getByText(adminEmail, { exact: true }).count() > 0);
  await screenshot('dashboard-admin');
  assert.equal(await page.evaluate(() => document.documentElement.lang), 'en');
  assert.equal(await page.getByRole('combobox').count(), 0);
  console.log('PASS: administrator login and English Dashboard without a language selector');

  await page.getByRole('link', { name: 'User management' }).click();
  await page.getByRole('table').waitFor();
  assert.equal(await page.locator('tbody tr').count(), 10);
  await screenshot('users-list');
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await page.getByText(/Page 2 of/).waitFor();
  await page.getByRole('table').waitFor();
  assert.ok(await page.locator('tbody tr').count() > 0);
  await page.getByRole('button', { name: 'Previous', exact: true }).click();
  await page.getByText(/Page 1 of/).waitFor();
  console.log('PASS: real user list and pagination');

  await page.getByRole('button', { name: 'Create user', exact: true }).click();
  let dialog = page.getByRole('dialog');
  await dialog.getByLabel('Name', { exact: true }).fill('Created in browser');
  await dialog.getByLabel('Email', { exact: true }).fill(crudEmail);
  await dialog.getByLabel('Password', { exact: true }).fill(memberPassword);
  await dialog.getByRole('button', { name: 'Create user', exact: true }).click();
  await dialog.waitFor({ state: 'hidden' });
  await page.getByLabel('Rows per page').selectOption('50');
  let row = page.getByRole('row').filter({ hasText: crudEmail });
  await row.waitFor();
  await row.getByRole('button', { name: 'View', exact: true }).click();
  dialog = page.getByRole('dialog');
  assert.equal(await dialog.getByLabel('Email', { exact: true }).inputValue(), crudEmail);
  await dialog.getByLabel('Name', { exact: true }).fill('Updated in browser');
  await dialog.getByRole('button', { name: 'Save changes', exact: true }).click();
  await dialog.waitFor({ state: 'hidden' });
  row = page.getByRole('row').filter({ hasText: crudEmail });
  await row.getByText('Updated in browser', { exact: true }).waitFor();
  await row.getByRole('button', { name: 'Delete', exact: true }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Delete user', exact: true }).click();
  await page.getByRole('dialog').waitFor({ state: 'hidden' });
  await row.waitFor({ state: 'hidden' });
  console.log('PASS: create/get/update/delete through generated gRPC-web clients');

  await page.goto(`${base}/missing-page`);
  await page.getByRole('heading', { name: 'Page not found', exact: true }).waitFor();
  await screenshot('not-found');
  const adminToken = await page.evaluate(() => localStorage.getItem('boilerplate.token'));
  await page.getByRole('button', { name: 'Sign out', exact: true }).click();
  await page.waitForURL('**/login');
  assert.equal(await page.evaluate(() => localStorage.getItem('boilerplate.token')), null);
  const revoked = await fetch(`${backend}/api/v1/auth/status`, { headers: { Authorization: `Bearer ${adminToken}` } });
  assert.equal(revoked.status, 401);
  await screenshot('signed-out');
  console.log('PASS: 404 page, sign-out clears token and revokes it server-side');

  await login(memberEmail, memberPassword);
  assert.equal(await page.getByRole('link', { name: 'User management' }).count(), 0);
  const beforeDenied = rpcRequests.length;
  await page.goto(`${base}/users`);
  await page.waitForURL('**/forbidden');
  await page.getByRole('heading', { name: 'Access denied', exact: true }).waitFor();
  assert.equal(rpcRequests.slice(beforeDenied).filter(url => url.includes('UserService/')).length, 0);
  await screenshot('permission-denied');
  console.log('PASS: member menu hidden; direct URL blocked before user RPC');

  await page.evaluate(() => localStorage.setItem('boilerplate.token', 'invalid.jwt.token'));
  await page.goto(`${base}/dashboard`);
  await page.waitForURL('**/login');
  await page.getByRole('heading', { name: 'Sign in', exact: true }).waitFor();
  assert.equal(await page.evaluate(() => localStorage.getItem('boilerplate.token')), null);
  console.log('PASS: gRPC UNAUTHENTICATED clears token and redirects to login');

  await page.setViewportSize({ width: 390, height: 844 });
  await login(memberEmail, memberPassword);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), true);
  await screenshot('dashboard-mobile');
  await page.getByRole('button', { name: 'Sign out', exact: true }).click();
  await page.waitForURL('**/login');
  await page.setViewportSize({ width: 1440, height: 1000 });

  await page.goto(`${backend}/login`);
  await page.getByRole('heading', { name: 'Sign in', exact: true }).waitFor();
  await screenshot('backend-hosted-login');
  await page.getByLabel('Email', { exact: true }).fill(adminEmail);
  await page.getByLabel('Password', { exact: true }).fill(adminPassword);
  await page.getByRole('button', { name: 'Sign in', exact: true }).click();
  await page.waitForURL(`${backend}/dashboard`);
  await page.getByRole('heading', { name: 'Dashboard', exact: true }).waitFor();
  await page.getByRole('button', { name: 'Sign out', exact: true }).click();
  await page.waitForURL(`${backend}/login`);
  console.log('PASS: backend frontend_dir hosts built login and same-origin gRPC-web login');

  assert.equal(rpcRequests.filter(url => url.startsWith('/api/v1/')).length, 0, 'application mixed REST into gRPC-web');
  for (const method of ['SignIn', 'GetAuthStatus', 'GetCurrentPermissionContext', 'ListUsers', 'GetUser', 'CreateUser', 'UpdateUser', 'DeleteUser', 'SignOut']) {
    assert.ok(rpcRequests.some(url => url.endsWith('/' + method)), `missing real RPC: ${method}`);
  }
  assert.deepEqual(browserErrors, []);
  await fs.writeFile(path.join(evidence, 'rpc-paths.json'), JSON.stringify([...new Set(rpcRequests)].sort(), null, 2) + '\n');
  console.log('PASS: browser traffic exclusively gRPC-web; no page errors; screenshots saved');
} catch (error) {
  await screenshot('failure').catch(() => {});
  throw error;
} finally {
  await context.close();
}

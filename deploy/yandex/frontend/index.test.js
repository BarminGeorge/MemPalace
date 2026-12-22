const assert = require('node:assert/strict');
const path = require('node:path');
const { test } = require('node:test');
const { createHandler } = require('./index');

const web = path.resolve(__dirname, '../../../frontend/web');
const handler = createHandler(web, 'test-front');

test('serves the trainer, anonymous core, and release version', async () => {
  const page = await handler({ rawPath: '/' });
  assert.equal(page.statusCode, 200);
  assert.match(page.headers['Content-Type'], /^text\/html/);
  assert.match(Buffer.from(page.body, 'base64').toString(), /js\/core\.js/);
  const core = await handler({ rawPath: '/js/core.js' });
  assert.equal(core.statusCode, 200);
  const script = Buffer.from(core.body, 'base64').toString();
  assert.match(script, /test-front/);
  assert.match(script, /\/api\/version/);
  assert.doesNotMatch(script, /\/api\/auth/);
});

test('rejects login assets, traversal and unknown paths', async () => {
  for (const rawPath of ['/login.html', '/js/pages/login.js', '/js/../setup.html', '/missing.html']) {
    assert.equal((await handler({ rawPath })).statusCode, 404, rawPath);
  }
});

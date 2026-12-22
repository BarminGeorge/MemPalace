'use strict';
const fs = require('node:fs/promises');
const path = require('node:path');

const types = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
};
const pages = new Set(['/setup.html', '/memorize.html', '/recall.html', '/result.html']);

function createHandler(root, version) {
  return async ({ rawPath }) => {
    const file = rawPath === '/' ? '/setup.html' : rawPath;
    const asset = typeof file === 'string' &&
      (/^\/(css|js)\/(pages\/)?[a-z-]+\.(css|js)$/.test(file) || file === '/styles.css');
    if ((!pages.has(file) && !asset) || file === '/js/pages/login.js') {
      return { statusCode: 404, body: 'Not found' };
    }
    const filename = file === '/js/core.js' ? path.join(__dirname, 'core.js') : path.join(root, file);
    try {
      let body = await fs.readFile(filename);
      if (file === '/js/core.js') {
        body = Buffer.concat([Buffer.from('window.MP_FRONT_VERSION = ' + JSON.stringify(version) + ';\n'), body]);
      }
      return {
        statusCode: 200,
        headers: {
          'Content-Type': types[path.extname(file)],
          'Cache-Control': 'no-store',
          'X-Content-Type-Options': 'nosniff',
        },
        isBase64Encoded: true,
        body: body.toString('base64'),
      };
    } catch (error) {
      if (error.code === 'ENOENT') return { statusCode: 404, body: 'Not found' };
      throw error;
    }
  };
}

module.exports = {
  createHandler,
  handler: createHandler(path.join(__dirname, 'web'), process.env.FRONT_VERSION || 'dev'),
};

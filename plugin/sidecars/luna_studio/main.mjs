import { readFileSync, statSync } from 'node:fs';
import { SidecarApp, Response } from 'sidecar_sdk';

const GATEWAY = (process.env.ARG_LUNA_URL || 'http://127.0.0.1:24180').replace(/\/+$/, '');

async function proxyGateway(path, opts = {}, timeoutMs = 20000) {
  const headers = { 'Content-Type': 'application/json', ...(opts.headers || {}) };
  if (process.env.ARG_LUNA_ADMIN_TOKEN) {
    headers['Authorization'] = `Bearer ${process.env.ARG_LUNA_ADMIN_TOKEN}`;
  }
  try {
    const res = await fetch(`${GATEWAY}${path}`, {
      ...opts,
      headers,
      signal: AbortSignal.timeout(timeoutMs),
    });
    const text = await res.text();
    let data;
    try {
      data = JSON.parse(text);
    } catch {
      data = { raw: text };
    }
    return new Response(JSON.stringify(data), {
      status: res.status,
      contentType: 'application/json; charset=utf-8',
    });
  } catch (err) {
    return new Response(JSON.stringify({ offline: true, error: String(err?.message || err) }), {
      status: 503,
      contentType: 'application/json; charset=utf-8',
    });
  }
}

const HTML_PATH = new URL('./ui.html', import.meta.url);
let htmlCache = { mtimeMs: -1, html: null };

function loadHTML() {
  const mtimeMs = statSync(HTML_PATH).mtimeMs;
  if (htmlCache.html === null || mtimeMs !== htmlCache.mtimeMs) {
    htmlCache = { mtimeMs, html: readFileSync(HTML_PATH, 'utf8') };
  }
  return htmlCache.html;
}

const app = new SidecarApp();

app.page('/', () => new Response(loadHTML(), { contentType: 'text/html; charset=utf-8' }));

app.api('/api/overview', () => proxyGateway('/api/v1/overview'), 'GET');
app.api('/api/presets', () => proxyGateway('/api/v1/presets'), 'GET');
app.api('/api/stats', () => proxyGateway('/api/v1/stats'), 'GET');
app.api('/api/activity', () => proxyGateway('/api/v1/activity'), 'GET');
app.api('/api/config', () => proxyGateway('/api/v1/config'), 'GET');
app.api('/api/config', (data) => proxyGateway('/api/v1/config?sync=1', { method: 'PUT', body: JSON.stringify(data || {}) }), 'PUT');
app.api('/api/config/export', () => proxyGateway('/api/v1/config/export?format=json'), 'GET');
app.api('/api/config/export/base64', () => proxyGateway('/api/v1/config/export?format=base64'), 'GET');
app.api('/api/config/import', (data) => proxyGateway('/api/v1/config/import', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/usage/series', (data) => proxyGateway('/api/v1/usage/series', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/usage/export', (data) => proxyGateway('/api/v1/usage/export', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/metrics/reset', () => proxyGateway('/api/v1/metrics/reset', { method: 'POST', body: '{}' }), 'POST');
app.api('/api/breaker/reset', () => proxyGateway('/api/v1/breaker/reset', { method: 'POST', body: '{}' }), 'POST');
app.api('/api/detect-local', () => proxyGateway('/api/v1/detect-local'), 'GET');
app.api('/api/detect-local', (data) => proxyGateway('/api/v1/detect-local', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/providers/from-preset', (data) => proxyGateway('/api/v1/providers/from-preset', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/providers/fetch-models', (data) => proxyGateway('/api/v1/providers/fetch-models', { method: 'POST', body: JSON.stringify(data || {}) }, 45000), 'POST');
app.api('/api/providers', (data) => proxyGateway('/api/v1/providers', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/providers/delete', (data) => proxyGateway('/api/v1/providers/delete', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/models/toggle', (data) => proxyGateway('/api/v1/models/toggle', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/routing', (data) => proxyGateway('/api/v1/routing', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/probe', (data) => proxyGateway('/api/v1/probe', { method: 'POST', body: JSON.stringify(data || {}) }, 30000), 'POST');
app.api('/api/tool-test', (data) => proxyGateway('/api/v1/tool-test', { method: 'POST', body: JSON.stringify(data || {}) }, 30000), 'POST');
app.api('/api/accounts', () => proxyGateway('/api/v1/accounts'), 'GET');
app.api('/api/accounts', (data) => proxyGateway('/api/v1/accounts', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/delete', (data) => proxyGateway('/api/v1/accounts/delete', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/strategy', (data) => proxyGateway('/api/v1/accounts/strategy', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/reset', (data) => proxyGateway('/api/v1/accounts/reset', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/oauth/start', (data) => proxyGateway('/api/v1/accounts/oauth/start', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/chatgpt/login', (data) => proxyGateway('/api/v1/accounts/chatgpt/login', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/chatgpt/status', () => proxyGateway('/api/v1/accounts/chatgpt/status'), 'GET');
app.api('/api/antigravity/status', () => proxyGateway('/api/v1/antigravity/status'), 'GET');
app.api('/api/antigravity/sync', (data) => proxyGateway('/api/v1/antigravity/sync', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/reload', () => proxyGateway('/api/v1/reload', { method: 'POST', body: '{}' }), 'POST');
app.api('/api/plugin/status', () => proxyGateway('/api/v1/plugin/status'), 'GET');
app.api('/api/update/check', () => proxyGateway('/api/v1/update/check?force=true'), 'GET');

app.run();

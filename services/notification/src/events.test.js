import assert from 'node:assert/strict';
import { test } from 'node:test';
import { createApp, hasValidSecret, isValidEvent } from './server.js';

const event = {
  event_id: 'damage_report.created:REP-001',
  type: 'damage_report.created',
  title: 'Laporan kerusakan baru',
  message: 'Crane perlu diperiksa',
  recipient_user_id: null,
  payload: { report_id: 1 },
};

test('accepts a supported notification event', () => {
  assert.equal(isValidEvent(event), true);
});

test('rejects unsupported or incomplete notification events', () => {
  assert.equal(isValidEvent({ ...event, type: 'asset.deleted' }), false);
  assert.equal(isValidEvent({ ...event, event_id: '' }), false);
  assert.equal(isValidEvent(null), false);
});

test('checks shared secret and rejects missing values', () => {
  assert.equal(hasValidSecret('internal-secret', 'internal-secret'), true);
  assert.equal(hasValidSecret('wrong', 'internal-secret'), false);
  assert.equal(hasValidSecret(undefined, 'internal-secret'), false);
});

test('event endpoint authenticates and stores an event once', async (t) => {
  const writes = [];
  const app = createApp({
    secret: 'internal-secret',
    pool: {
      query: async () => [[{ ok: 1 }], []],
      execute: async (_sql, values) => {
        writes.push(values);
        return [{ affectedRows: 1 }, []];
      },
    },
  });
  const server = app.listen(0);
  t.after(() => server.close());
  await new Promise((resolve) => server.once('listening', resolve));
  const address = server.address();
  const url = `http://127.0.0.1:${address.port}/events`;

  const unauthorized = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(event) });
  assert.equal(unauthorized.status, 401);
  const accepted = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-Notification-Secret': 'internal-secret' },
    body: JSON.stringify(event),
  });
  assert.equal(accepted.status, 202);
  assert.equal(writes.length, 1);
});

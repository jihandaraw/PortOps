import crypto from 'node:crypto';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import dotenv from 'dotenv';
import express from 'express';
import mysql from 'mysql2/promise';

const here = path.dirname(fileURLToPath(import.meta.url));
dotenv.config({ path: path.resolve(here, '../../../.env') });

export const allowedEventTypes = new Set([
  'damage_report.created',
  'damage_report.status_changed',
  'work_order.created',
  'work_order.status_changed',
]);

export function isValidEvent(event) {
  return Boolean(
    event &&
      typeof event.event_id === 'string' && event.event_id.length > 0 && event.event_id.length <= 120 &&
      allowedEventTypes.has(event.type) &&
      typeof event.title === 'string' && event.title.length > 0 && event.title.length <= 180 &&
      typeof event.message === 'string' && event.message.length > 0 &&
      (event.recipient_user_id == null || Number.isInteger(event.recipient_user_id)) &&
      (event.payload == null || typeof event.payload === 'object')
  );
}

export function hasValidSecret(received, expected) {
  if (typeof received !== 'string' || typeof expected !== 'string' || expected.length === 0) return false;
  const actualBuffer = Buffer.from(received);
  const expectedBuffer = Buffer.from(expected);
  return actualBuffer.length === expectedBuffer.length && crypto.timingSafeEqual(actualBuffer, expectedBuffer);
}

export function createApp({ pool, secret }) {
  const app = express();
  app.use(express.json({ limit: '1mb' }));

  app.get('/health', async (_req, res) => {
    try {
      await pool.query('SELECT 1');
      res.json({ service: 'portops-notification', status: 'ok', database: 'ok' });
    } catch {
      res.status(503).json({ service: 'portops-notification', status: 'unavailable', database: 'unavailable' });
    }
  });

  app.post('/events', async (req, res) => {
    if (!hasValidSecret(req.get('X-Notification-Secret'), secret)) {
      return res.status(401).json({ error: 'event secret tidak valid' });
    }
    if (!isValidEvent(req.body)) {
      return res.status(400).json({ error: 'format event tidak valid' });
    }
    try {
      const [result] = await pool.execute(
        `INSERT IGNORE INTO notifications
          (event_id, user_id, event_type, title, message, payload)
         VALUES (?, ?, ?, ?, ?, ?)`,
        [
          req.body.event_id,
          req.body.recipient_user_id ?? null,
          req.body.type,
          req.body.title,
          req.body.message,
          req.body.payload == null ? null : JSON.stringify(req.body.payload),
        ],
      );
      console.log(`Notification event ${req.body.event_id} ${result.affectedRows === 0 ? 'already stored' : 'stored'}`);
      return res.status(result.affectedRows === 0 ? 200 : 202).json({
        accepted: true,
        duplicate: result.affectedRows === 0,
        event_id: req.body.event_id,
      });
    } catch (error) {
      console.error('Failed to store notification event:', error.message);
      return res.status(500).json({ error: 'gagal menyimpan notifikasi' });
    }
  });

  return app;
}

function start() {
  const pool = mysql.createPool({
    host: process.env.PORTOPS_DB_HOST || '127.0.0.1',
    port: Number(process.env.PORTOPS_DB_PORT || 3306),
    user: process.env.PORTOPS_DB_USER || 'portops_app',
    password: process.env.PORTOPS_DB_PASSWORD || '',
    database: process.env.PORTOPS_DB_NAME || 'portops',
    waitForConnections: true,
    connectionLimit: 5,
    charset: 'utf8mb4',
  });
  const port = Number(process.env.PORTOPS_NOTIFICATION_PORT || 8090);
  const secret = process.env.PORTOPS_NOTIFICATION_SECRET;
  if (!secret) throw new Error('PORTOPS_NOTIFICATION_SECRET wajib diisi pada .env');
  createApp({ pool, secret }).listen(port, () => {
    console.log(`Notification service listening on port ${port}`);
  });
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) start();

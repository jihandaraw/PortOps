USE portops;

ALTER TABLE notifications
  ADD COLUMN event_id VARCHAR(120) NULL AFTER id,
  ADD UNIQUE KEY uq_notifications_event_id (event_id);

DROP TABLE IF EXISTS reminders;
ALTER TABLE daily_logs
    DROP COLUMN IF EXISTS supplements,
    DROP COLUMN IF EXISTS supplement_taken;

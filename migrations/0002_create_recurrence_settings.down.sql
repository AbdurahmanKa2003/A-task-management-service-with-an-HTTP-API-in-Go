DROP TABLE IF EXISTS recurrence_settings;
DROP TYPE IF EXISTS even_odd_type;
DROP TYPE IF EXISTS recurrence_type;

ALTER TABLE tasks
    DROP COLUMN IF EXISTS template_id,
    DROP COLUMN IF EXISTS is_template,
    DROP COLUMN IF EXISTS scheduled_at;

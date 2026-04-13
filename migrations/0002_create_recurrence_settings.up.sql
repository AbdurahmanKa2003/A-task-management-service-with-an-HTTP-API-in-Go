
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS scheduled_at   TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS is_template    BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS template_id    BIGINT REFERENCES tasks (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_template_id ON tasks (template_id);


CREATE TYPE recurrence_type AS ENUM ('daily', 'monthly', 'specific', 'even_odd');
CREATE TYPE even_odd_type   AS ENUM ('even', 'odd');

CREATE TABLE IF NOT EXISTS recurrence_settings (
    id              BIGSERIAL PRIMARY KEY,
    task_id         BIGINT NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,

    type            recurrence_type NOT NULL,

    
    interval_days   INT CHECK (interval_days >= 1),

    
    month_day       INT CHECK (month_day BETWEEN 1 AND 30),

   
    specific_dates  DATE[],

   
    even_odd        even_odd_type,

    
    starts_at       DATE,

 
    ends_at         DATE,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),


    last_scheduled_at DATE,

    CONSTRAINT recurrence_settings_task_id_unique UNIQUE (task_id)
);

CREATE INDEX IF NOT EXISTS idx_recurrence_settings_task_id ON recurrence_settings (task_id);

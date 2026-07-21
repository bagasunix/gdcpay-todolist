CREATE TABLE IF NOT EXISTS task_logs (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id          UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    actor_user_id    UUID NOT NULL REFERENCES users(id),
    from_assignee_id UUID REFERENCES users(id),
    to_assignee_id   UUID REFERENCES users(id),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_task_logs_task_id ON task_logs (task_id);

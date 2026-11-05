CREATE TABLE IF NOT EXISTS users (
    id          TEXT PRIMARY KEY,
    wx_openid   TEXT UNIQUE,
    nickname    TEXT,
    status      TEXT NOT NULL DEFAULT 'active',
    created_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS families (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT NOT NULL,
    name        TEXT NOT NULL,
    created_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS children (
    id          TEXT PRIMARY KEY,
    family_id   TEXT NOT NULL,
    name        TEXT NOT NULL,
    grade       INTEGER NOT NULL,
    avatar      TEXT,
    created_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
    id                 TEXT PRIMARY KEY,
    family_id          TEXT,
    client_id          TEXT NOT NULL UNIQUE,
    default_child_id   TEXT,
    name               TEXT,
    model              TEXT,
    brand              TEXT,
    android_version    TEXT,
    sdk_int            INTEGER,
    app_version        TEXT,
    status             TEXT NOT NULL DEFAULT 'unbound',
    last_seen_at       TEXT,
    token_hash         TEXT,
    pin_verifier       TEXT,
    capabilities_json  TEXT,
    created_at         TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS device_children (
    device_id  TEXT NOT NULL,
    child_id   TEXT NOT NULL,
    enabled    INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    PRIMARY KEY (device_id, child_id)
);

CREATE TABLE IF NOT EXISTS pairing_codes (
    id            TEXT PRIMARY KEY,
    device_id     TEXT NOT NULL,
    token_hash    TEXT NOT NULL UNIQUE,
    code          TEXT NOT NULL,
    expires_at    TEXT NOT NULL,
    used_at       TEXT,
    bound_at      TEXT,
    attempts      INTEGER NOT NULL DEFAULT 0,
    issued_token  TEXT,
    created_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_pairing_code ON pairing_codes(code, used_at);

CREATE TABLE IF NOT EXISTS questions (
    id            TEXT PRIMARY KEY,
    family_id     TEXT,
    subject       TEXT NOT NULL,
    grade         INTEGER NOT NULL,
    type          TEXT NOT NULL DEFAULT 'choice',
    stem          TEXT NOT NULL,
    options_json  TEXT NOT NULL,
    answer_json   TEXT NOT NULL,
    explanation   TEXT,
    difficulty    TEXT,
    image_url     TEXT,
    status        TEXT NOT NULL DEFAULT 'active',
    source        TEXT NOT NULL DEFAULT 'builtin',
    created_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_questions_scope ON questions(grade, subject, status);

CREATE TABLE IF NOT EXISTS device_configs (
    device_id            TEXT PRIMARY KEY,
    unlock_minutes       INTEGER NOT NULL DEFAULT 10,
    daily_limit_minutes  INTEGER NOT NULL DEFAULT 60,
    subjects_json        TEXT NOT NULL,
    show_timer           TEXT NOT NULL DEFAULT 'always',
    difficulty           TEXT NOT NULL DEFAULT 'normal',
    show_explanation     INTEGER NOT NULL DEFAULT 1,
    wrong_review         INTEGER NOT NULL DEFAULT 1,
    cooldown             INTEGER NOT NULL DEFAULT 1,
    required_correct     INTEGER NOT NULL DEFAULT 0,
    wrong_reduction      INTEGER NOT NULL DEFAULT 1,
    mastery_threshold    INTEGER NOT NULL DEFAULT 2,
    offline_rules_json   TEXT NOT NULL,
    penalty_json         TEXT NOT NULL,
    pinned_question_id   TEXT,
    version              INTEGER NOT NULL DEFAULT 1,
    updated_at           TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS attempts (
    id                 TEXT PRIMARY KEY,
    device_id          TEXT NOT NULL,
    child_id           TEXT NOT NULL,
    question_id        TEXT NOT NULL,
    question_source    TEXT NOT NULL DEFAULT 'builtin',
    answer_json        TEXT NOT NULL,
    is_correct         INTEGER NOT NULL,
    duration_ms        INTEGER NOT NULL DEFAULT 0,
    answered_at        TEXT NOT NULL,
    offline            INTEGER NOT NULL DEFAULT 0,
    client_attempt_id  TEXT NOT NULL UNIQUE,
    created_at         TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_attempts_child_time ON attempts(child_id, answered_at);

CREATE TABLE IF NOT EXISTS question_serves (
    id             TEXT PRIMARY KEY,
    device_id      TEXT NOT NULL,
    child_id       TEXT NOT NULL,
    question_id    TEXT NOT NULL,
    correct_index  INTEGER NOT NULL,
    served_at      TEXT NOT NULL,
    consumed_at    TEXT
);

CREATE INDEX IF NOT EXISTS idx_serves_device ON question_serves(device_id, served_at);

CREATE TABLE IF NOT EXISTS wrong_questions (
    id              TEXT PRIMARY KEY,
    child_id        TEXT NOT NULL,
    question_source TEXT NOT NULL,
    question_id     TEXT NOT NULL,
    wrong_count     INTEGER NOT NULL DEFAULT 0,
    correct_streak  INTEGER NOT NULL DEFAULT 0,
    last_wrong_at   TEXT,
    last_seen_at    TEXT,
    next_review_at  TEXT,
    status          TEXT NOT NULL DEFAULT 'pending',
    pinned          INTEGER NOT NULL DEFAULT 0,
    UNIQUE (child_id, question_source, question_id)
);

CREATE INDEX IF NOT EXISTS idx_wrong_due ON wrong_questions(child_id, status, next_review_at);

CREATE TABLE IF NOT EXISTS device_states (
    device_id           TEXT PRIMARY KEY,
    phase               TEXT NOT NULL,
    child_id            TEXT,
    remaining_seconds   INTEGER NOT NULL DEFAULT 0,
    daily_used_seconds  INTEGER NOT NULL DEFAULT 0,
    updated_at          TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS watch_sessions (
    id              TEXT PRIMARY KEY,
    device_id       TEXT NOT NULL,
    child_id        TEXT NOT NULL,
    started_at      TEXT NOT NULL,
    ended_at        TEXT,
    granted_seconds INTEGER NOT NULL DEFAULT 0,
    actual_seconds  INTEGER NOT NULL DEFAULT 0,
    end_reason      TEXT,
    source          TEXT,
    offline         INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS daily_usage (
    child_id             TEXT NOT NULL,
    usage_date           TEXT NOT NULL,
    watched_seconds      INTEGER NOT NULL DEFAULT 0,
    unlock_count         INTEGER NOT NULL DEFAULT 0,
    offline_unlock_count INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (child_id, usage_date)
);

CREATE TABLE IF NOT EXISTS commands (
    id            TEXT PRIMARY KEY,
    device_id     TEXT NOT NULL,
    type          TEXT NOT NULL,
    payload_json  TEXT NOT NULL,
    status        TEXT NOT NULL DEFAULT 'pending',
    created_by    TEXT NOT NULL,
    created_at    TEXT NOT NULL,
    delivered_at  TEXT,
    acked_at      TEXT,
    result_json   TEXT,
    client_request_id TEXT,
    expires_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_commands_device ON commands(device_id, status);

-- 家长端下发指令的幂等键：同一台设备上重复提交同一操作只落一条指令。
CREATE UNIQUE INDEX IF NOT EXISTS idx_commands_idempotency
    ON commands(device_id, client_request_id)
    WHERE client_request_id IS NOT NULL AND client_request_id <> '';

CREATE TABLE IF NOT EXISTS audit_logs (
    id          TEXT PRIMARY KEY,
    actor_type  TEXT NOT NULL,
    actor_id    TEXT NOT NULL,
    action      TEXT NOT NULL,
    target      TEXT,
    payload_json TEXT,
    ip          TEXT,
    created_at  TEXT NOT NULL
);

-- 家长端设置：PIN 摘要与订阅套餐按家庭隔离，M2 不接支付，套餐由运营侧写入。
CREATE TABLE IF NOT EXISTS family_settings (
    family_id   TEXT PRIMARY KEY,
    pin_hash    TEXT NOT NULL DEFAULT '',
    plan        TEXT NOT NULL DEFAULT 'free',
    pin_fail_count   INTEGER NOT NULL DEFAULT 0,
    pin_locked_until TEXT NOT NULL DEFAULT '',
    updated_at  TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_attempts_time ON attempts(answered_at);
CREATE INDEX IF NOT EXISTS idx_wrong_child ON wrong_questions(child_id, status);
CREATE INDEX IF NOT EXISTS idx_commands_created ON commands(device_id, created_at DESC);


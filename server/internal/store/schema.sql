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
    -- 设备管理（参考 StudyOnTV 家长面板）：家长自定义备注 + TV 上报的管控能力快照。
    -- 上报内容由服务端白名单收敛，不信任设备自报的任意字段。
    note               TEXT NOT NULL DEFAULT '',
    health_json        TEXT NOT NULL DEFAULT '',
    health_at          TEXT NOT NULL DEFAULT '',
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
    chapter       TEXT NOT NULL DEFAULT '',
    topic         TEXT NOT NULL DEFAULT '',
    stars         INTEGER NOT NULL DEFAULT 3,
    created_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_questions_scope ON questions(grade, subject, status);

-- 题组：把若干道题组织成一个可整体下发、整体复用的学习单元。
-- family_id 为空表示内置/运营题组，所有家庭可见；group_size 与 pass_ratio 是
-- 参考 StudyOnTV「每组题量 / 答对比例」的按组闯关口径，供后续按组结算使用。
CREATE TABLE IF NOT EXISTS question_groups (
    id           TEXT PRIMARY KEY,
    family_id    TEXT,
    name         TEXT NOT NULL,
    subject      TEXT NOT NULL DEFAULT '',
    grade        INTEGER NOT NULL DEFAULT 0,
    chapter      TEXT NOT NULL DEFAULT '',
    description  TEXT NOT NULL DEFAULT '',
    group_size   INTEGER NOT NULL DEFAULT 5,
    pass_ratio   REAL NOT NULL DEFAULT 0.6,
    source       TEXT NOT NULL DEFAULT 'manual',
    status       TEXT NOT NULL DEFAULT 'active',
    created_at   TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_groups_scope ON question_groups(family_id, status, grade, subject);

-- 组内题目按 position 固定顺序；同一题在同一组内只出现一次。
CREATE TABLE IF NOT EXISTS question_group_items (
    group_id    TEXT NOT NULL,
    question_id TEXT NOT NULL,
    position    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (group_id, question_id)
);

CREATE INDEX IF NOT EXISTS idx_group_items_order ON question_group_items(group_id, position);

-- AI 出题草稿：生成结果绝不直接进正式题库，先落草稿由家长/运营审核。
-- payload_json 存规范化后的单题，review_json 存审题结论，status 决定能否审批。
CREATE TABLE IF NOT EXISTS ai_drafts (
    id           TEXT PRIMARY KEY,
    family_id    TEXT,
    batch_id     TEXT NOT NULL,
    payload_json TEXT NOT NULL,
    review_json  TEXT NOT NULL DEFAULT '{}',
    status       TEXT NOT NULL DEFAULT 'pending',
    group_id     TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_drafts_scope ON ai_drafts(family_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ai_drafts_batch ON ai_drafts(batch_id);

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
    question_group_id    TEXT NOT NULL DEFAULT '',
    group_size           INTEGER NOT NULL DEFAULT 5,
    pass_ratio           REAL NOT NULL DEFAULT 0.6,
    study_plan_json      TEXT NOT NULL DEFAULT '',
    schedule_enabled     INTEGER NOT NULL DEFAULT 0,
    schedule_start       TEXT NOT NULL DEFAULT '17:00',
    schedule_end         TEXT NOT NULL DEFAULT '20:00',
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
    consumed_at    TEXT,
    -- 出题语境：normal(组任务) / practice(加练池) / review(间隔重复)。
    -- 判分时回查，避免客户端把加练题报成普通题来提前领奖。
    context        TEXT NOT NULL DEFAULT 'normal'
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

-- 家长端设置：PIN 摘要与订阅套餐按家庭隔离。
-- plan_expires_at 为空表示「无到期时间」（免费版，或运营手工长期开通）。
-- 到期判断一律按 RFC3339 比较，不用布尔字段，避免过期后还要跑定时任务改状态。
CREATE TABLE IF NOT EXISTS family_settings (
    family_id   TEXT PRIMARY KEY,
    pin_hash    TEXT NOT NULL DEFAULT '',
    plan        TEXT NOT NULL DEFAULT 'free',
    pin_fail_count   INTEGER NOT NULL DEFAULT 0,
    pin_locked_until TEXT NOT NULL DEFAULT '',
    plan_started_at  TEXT NOT NULL DEFAULT '',
    plan_expires_at  TEXT NOT NULL DEFAULT '',
    plan_source      TEXT NOT NULL DEFAULT '',
    updated_at  TEXT NOT NULL
);

-- 支付订单（方案 §19）。状态机：
--   pending → delivered（发货成功，权益已生效）
--   pending → closed（用户取消/超时关闭）    pending/delivered → failed
--   delivered → refunded（微信退款完成）
-- wx_order_id 是微信侧支付单号，发货推送重放时用它做幂等；
-- out_trade_no 是我们自己的业务单号，下单时生成、对客户端可见。
CREATE TABLE IF NOT EXISTS orders (
    id               TEXT PRIMARY KEY,
    family_id        TEXT NOT NULL,
    user_id          TEXT NOT NULL,
    openid           TEXT NOT NULL DEFAULT '',
    out_trade_no     TEXT NOT NULL,
    plan             TEXT NOT NULL,
    product_id       TEXT NOT NULL,
    amount_cents     INTEGER NOT NULL,
    currency         TEXT NOT NULL DEFAULT 'CNY',
    quantity         INTEGER NOT NULL DEFAULT 1,
    status           TEXT NOT NULL DEFAULT 'pending',
    channel          TEXT NOT NULL DEFAULT 'wechat_virtual',
    env              INTEGER NOT NULL DEFAULT 0,
    wx_order_id      TEXT NOT NULL DEFAULT '',
    transaction_id   TEXT NOT NULL DEFAULT '',
    paid_at          TEXT NOT NULL DEFAULT '',
    delivered_at     TEXT NOT NULL DEFAULT '',
    refunded_at      TEXT NOT NULL DEFAULT '',
    refund_fee_cents INTEGER NOT NULL DEFAULT 0,
    period_start     TEXT NOT NULL DEFAULT '',
    period_end       TEXT NOT NULL DEFAULT '',
    fail_reason      TEXT NOT NULL DEFAULT '',
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_out_trade_no ON orders(out_trade_no);

-- 微信侧单号全局唯一：同一笔支付被重复推送时只能命中同一条订单。
CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_wx_order
    ON orders(wx_order_id)
    WHERE wx_order_id <> '';

CREATE INDEX IF NOT EXISTS idx_orders_family ON orders(family_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status, created_at);

CREATE INDEX IF NOT EXISTS idx_attempts_time ON attempts(answered_at);
CREATE INDEX IF NOT EXISTS idx_wrong_child ON wrong_questions(child_id, status);
CREATE INDEX IF NOT EXISTS idx_commands_created ON commands(device_id, created_at DESC);

-- 学习计划：参考 StudyOnTV「每天最多几组 / 累计加练池 / 间隔重复 / 星级奖励」。
-- 所有状态按 child_id 维度保存，跨设备、跨重启延续；每日进度以 usage_date
-- （Asia/Shanghai 自然日）为主键，天然零点重置，加练池与熟练度则不放日期，跨天保留。
CREATE TABLE IF NOT EXISTS study_days (
    child_id           TEXT NOT NULL,
    usage_date         TEXT NOT NULL,
    groups_target      INTEGER NOT NULL DEFAULT 0,
    groups_done        INTEGER NOT NULL DEFAULT 0,
    groups_passed      INTEGER NOT NULL DEFAULT 0,
    questions_answered INTEGER NOT NULL DEFAULT 0,
    questions_correct  INTEGER NOT NULL DEFAULT 0,
    reward_minutes     INTEGER NOT NULL DEFAULT 0,
    updated_at         TEXT NOT NULL,
    PRIMARY KEY (child_id, usage_date)
);

-- 一组一任务：规则（题量/答对比例/奖励）在开始时固定，中途改配置不影响已答的组。
CREATE TABLE IF NOT EXISTS study_tasks (
    id               TEXT PRIMARY KEY,
    child_id         TEXT NOT NULL,
    usage_date       TEXT NOT NULL,
    seq              INTEGER NOT NULL,
    group_id         TEXT NOT NULL DEFAULT '',
    size             INTEGER NOT NULL,
    required_correct INTEGER NOT NULL,
    answered         INTEGER NOT NULL DEFAULT 0,
    correct          INTEGER NOT NULL DEFAULT 0,
    reward_minutes   INTEGER NOT NULL DEFAULT 0,
    status           TEXT NOT NULL DEFAULT 'active',
    created_at       TEXT NOT NULL,
    completed_at     TEXT,
    UNIQUE (child_id, usage_date, seq)
);

-- 加练池：每累计答错 N 题增加 M 道待做；答对一道扣一道；跨天与重启不清零。
CREATE TABLE IF NOT EXISTS study_practice_pool (
    child_id    TEXT PRIMARY KEY,
    pending     INTEGER NOT NULL DEFAULT 0,
    wrong_accum INTEGER NOT NULL DEFAULT 0,
    updated_at  TEXT NOT NULL
);

-- SM-2 简化熟练度：level 0 初始，答对后 1 天 / 6 天 / 逐级翻倍，答错回落 10 分钟。
CREATE TABLE IF NOT EXISTS question_reviews (
    child_id     TEXT NOT NULL,
    question_id  TEXT NOT NULL,
    level        INTEGER NOT NULL DEFAULT 0,
    due_at       TEXT NOT NULL,
    review_count INTEGER NOT NULL DEFAULT 0,
    last_correct INTEGER NOT NULL DEFAULT 0,
    updated_at   TEXT NOT NULL,
    PRIMARY KEY (child_id, question_id)
);

-- 奖励领取记录：同一组任务只能领一次，重复提交不会重复发放时长。
CREATE TABLE IF NOT EXISTS study_rewards (
    id          TEXT PRIMARY KEY,
    child_id    TEXT NOT NULL,
    usage_date  TEXT NOT NULL,
    task_id     TEXT NOT NULL,
    minutes     INTEGER NOT NULL,
    claimed_at  TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    UNIQUE (child_id, usage_date, task_id)
);

-- 结算幂等账本：TV 弱网重发同一条作答时，InsertAttempt 会回放旧结果，
-- 学习计划侧也必须只结算一次，否则加练池和奖励会被重复扣/发。
CREATE TABLE IF NOT EXISTS study_answer_ledger (
    attempt_id TEXT PRIMARY KEY,
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_reviews_due ON question_reviews(child_id, due_at);
CREATE INDEX IF NOT EXISTS idx_study_tasks_day ON study_tasks(child_id, usage_date, seq);
CREATE INDEX IF NOT EXISTS idx_study_rewards_day ON study_rewards(child_id, usage_date);

-- TV 客户端版本发布：运营在后台登记，家长端/设备端只读最新版。
-- 借鉴 StudyOnTV「检查更新 / 普通提示 / [force] 强制更新 / 下载前校验」，
-- 本项目是云端多家庭，发布源必须是自家服务端，不让设备直连第三方 CDN。
-- status: published 已发布 / draft 草稿 / retired 已下线。
CREATE TABLE IF NOT EXISTS app_releases (
    id            TEXT PRIMARY KEY,
    platform      TEXT NOT NULL DEFAULT 'tv',
    version       TEXT NOT NULL,
    version_code  INTEGER NOT NULL DEFAULT 0,
    notes         TEXT NOT NULL DEFAULT '',
    force_update  INTEGER NOT NULL DEFAULT 0,
    download_url  TEXT NOT NULL DEFAULT '',
    sha256        TEXT NOT NULL DEFAULT '',
    min_sdk       INTEGER NOT NULL DEFAULT 0,
    status        TEXT NOT NULL DEFAULT 'published',
    published_at  TEXT NOT NULL DEFAULT '',
    created_by    TEXT NOT NULL DEFAULT '',
    created_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_releases_lookup ON app_releases(platform, status, version_code DESC);


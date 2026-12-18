CREATE TABLE links (
    code VARCHAR(64) PRIMARY KEY NOT NULL,
    target_url TEXT NOT NULL,
    redirect_mode VARCHAR(4) NOT NULL,
    status_code INTEGER NOT NULL,
    delay_seconds INTEGER NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    CHECK (
        (redirect_mode = 'http' AND status_code IN (301, 302, 303, 307, 308) AND delay_seconds = 0 AND message = '')
        OR (redirect_mode = 'html' AND status_code = 0 AND delay_seconds BETWEEN 0 AND 3600)
    )
);

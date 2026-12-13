-- +goose Up

-- Keeps updated_at current on every UPDATE.
-- +goose StatementBegin
CREATE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Tour requests: the parent proposes a day, the owner confirms manually.
CREATE TABLE tour_requests (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    parent_name    TEXT        NOT NULL,
    email          TEXT        NOT NULL,
    phone          TEXT        NOT NULL,
    preferred_date DATE        NOT NULL,
    preferred_time TEXT        NOT NULL DEFAULT 'no_preference'
        CHECK (preferred_time IN ('morning', 'afternoon', 'no_preference')),
    message        TEXT,
    status         TEXT        NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'confirmed', 'declined')),
    confirmed_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT tour_requests_confirmed_has_date
        CHECK (status <> 'confirmed' OR confirmed_at IS NOT NULL)
);
CREATE INDEX tour_requests_status_idx ON tour_requests (status);
CREATE INDEX tour_requests_created_at_idx ON tour_requests (created_at);
CREATE TRIGGER tour_requests_set_updated_at
    BEFORE UPDATE ON tour_requests
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Enrollment inquiries: minimal data about the child (first name, age).
CREATE TABLE enrollment_inquiries (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    parent_name        TEXT        NOT NULL,
    email              TEXT        NOT NULL,
    phone              TEXT        NOT NULL,
    child_first_name   TEXT        NOT NULL,
    child_age_months   INTEGER     NOT NULL
        CHECK (child_age_months BETWEEN 0 AND 216),
    program            TEXT        NOT NULL
        CHECK (program IN ('infant', 'toddler', 'preschool', 'school_age',
                           'before_after_school', 'summer_camp')),
    desired_start_date DATE        NOT NULL,
    message            TEXT,
    status             TEXT        NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'handled')),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX enrollment_inquiries_status_idx ON enrollment_inquiries (status);
CREATE INDEX enrollment_inquiries_created_at_idx ON enrollment_inquiries (created_at);
CREATE TRIGGER enrollment_inquiries_set_updated_at
    BEFORE UPDATE ON enrollment_inquiries
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Contact form messages.
CREATE TABLE contact_messages (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    email      TEXT        NOT NULL,
    phone      TEXT,
    message    TEXT        NOT NULL,
    status     TEXT        NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'handled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX contact_messages_status_idx ON contact_messages (status);
CREATE INDEX contact_messages_created_at_idx ON contact_messages (created_at);
CREATE TRIGGER contact_messages_set_updated_at
    BEFORE UPDATE ON contact_messages
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Reviews: published only once approved by the owner.
CREATE TABLE reviews (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    author_name TEXT        NOT NULL,
    rating      SMALLINT    NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment     TEXT        NOT NULL,
    status      TEXT        NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX reviews_status_created_at_idx ON reviews (status, created_at);
CREATE TRIGGER reviews_set_updated_at
    BEFORE UPDATE ON reviews
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Admin accounts. Usernames are stored in lowercase.
CREATE TABLE admin_users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username      TEXT        NOT NULL UNIQUE CHECK (username = lower(username)),
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER admin_users_set_updated_at
    BEFORE UPDATE ON admin_users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Admin sessions. Only a hash of the cookie token is stored.
CREATE TABLE admin_sessions (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    token_hash    BYTEA       NOT NULL UNIQUE,
    admin_user_id BIGINT      NOT NULL REFERENCES admin_users (id) ON DELETE CASCADE,
    expires_at    TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX admin_sessions_admin_user_id_idx ON admin_sessions (admin_user_id);
CREATE INDEX admin_sessions_expires_at_idx ON admin_sessions (expires_at);
CREATE TRIGGER admin_sessions_set_updated_at
    BEFORE UPDATE ON admin_sessions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE admin_sessions;
DROP TABLE admin_users;
DROP TABLE reviews;
DROP TABLE contact_messages;
DROP TABLE enrollment_inquiries;
DROP TABLE tour_requests;
DROP FUNCTION set_updated_at();

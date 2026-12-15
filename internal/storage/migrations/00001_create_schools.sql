-- Creates the tenant table (schools) and the shared helpers that every
-- tenant-owned table's row-level security (RLS) policy relies on.
--
-- Roles (created outside migrations, see deploy/postgres/initdb.sh):
--   admin role  : runs migrations and onboards schools. Must be a superuser
--                 or have BYPASSRLS, because FORCE ROW LEVEL SECURITY below
--                 applies even to the table owner.
--   school_app  : what the running web app connects as. Not the owner, not a
--                 superuser, no BYPASSRLS, so every policy applies to it.

-- +goose Up

-- current_school_id returns the school the current transaction acts for.
-- The app sets it at the start of each transaction with
--   SELECT set_config('app.current_school_id', '<uuid>', true)
-- (the final "true" makes it transaction-local, like SET LOCAL).
--
-- If it was never set, the result is NULL, and "x = NULL" is never true, so
-- RLS policies match no rows: forgetting to set it hides everything rather
-- than exposing everything. NULLIF handles the empty string PostgreSQL
-- returns once the setting has been used earlier on the same connection.
-- +goose StatementBegin
CREATE FUNCTION current_school_id() RETURNS uuid
LANGUAGE sql STABLE
AS $$
    SELECT NULLIF(current_setting('app.current_school_id', true), '')::uuid
$$;
-- +goose StatementEnd

-- set_updated_at keeps updated_at correct on every UPDATE, so application
-- code never has to remember it.
-- +goose StatementBegin
CREATE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- One row per school using the system.
CREATE TABLE schools (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),  -- time-ordered UUID (PostgreSQL 18+)
    code        text NOT NULL,                      -- short unique handle, e.g. 'stmarys'
    name        text NOT NULL,
    motto       text NOT NULL DEFAULT '',
    logo_url    text NOT NULL DEFAULT '',
    email       text NOT NULL DEFAULT '',
    phone       text NOT NULL DEFAULT '',
    address     text NOT NULL DEFAULT '',
    ges_number  text NOT NULL DEFAULT '',           -- Ghana Education Service registration number
    waec_no     text NOT NULL DEFAULT '',           -- WAEC centre number
    status      text NOT NULL DEFAULT 'active',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT schools_code_key UNIQUE (code),
    CONSTRAINT schools_code_format CHECK (code ~ '^[a-z0-9-]{2,40}$'),
    CONSTRAINT schools_status_valid CHECK (status IN ('active', 'suspended'))
);

-- GES and WAEC numbers belong to one school each, but may be blank for many
-- schools, so uniqueness applies only to non-empty values.
CREATE UNIQUE INDEX schools_ges_number_key ON schools (ges_number) WHERE ges_number <> '';
CREATE UNIQUE INDEX schools_waec_no_key    ON schools (waec_no)    WHERE waec_no    <> '';

CREATE TRIGGER schools_set_updated_at
    BEFORE UPDATE ON schools
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- A school can see and edit only its own row.
ALTER TABLE schools ENABLE ROW LEVEL SECURITY;
ALTER TABLE schools FORCE ROW LEVEL SECURITY;

CREATE POLICY school_isolation ON schools
    USING      (id = current_school_id())
    WITH CHECK (id = current_school_id());

-- The app may read its school and edit its profile. It may NOT create or
-- delete schools, or change code/status: those are admin-only actions.
GRANT SELECT ON schools TO school_app;
GRANT UPDATE (name, motto, logo_url, email, phone, address, ges_number, waec_no)
    ON schools TO school_app;

-- +goose Down
DROP TABLE schools;
DROP FUNCTION set_updated_at();
DROP FUNCTION current_school_id();

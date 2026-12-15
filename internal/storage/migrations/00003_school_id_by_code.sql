-- Lets the web app turn a school code from the URL (e.g. /s/stmarys/...)
-- into the school's ID, which it needs before it can act for that school.
--
-- The app role cannot do this with a normal query: row-level security hides
-- every school row until a current school is set. This function runs with
-- its owner's rights (SECURITY DEFINER), so it can look past RLS, but it only
-- reveals the ID for an exact code. It cannot list schools or return any
-- other column.

-- +goose Up

-- +goose StatementBegin
CREATE FUNCTION school_id_by_code(school_code text) RETURNS uuid
LANGUAGE sql STABLE
SECURITY DEFINER
-- A fixed search_path stops a caller from substituting their own "schools"
-- table; required practice for every SECURITY DEFINER function.
SET search_path = pg_catalog, public
AS $$
    SELECT id FROM public.schools WHERE code = lower(btrim(school_code))
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION school_id_by_code(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION school_id_by_code(text) TO school_app;

-- +goose Down
DROP FUNCTION school_id_by_code(text);

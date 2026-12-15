-- Creates the students table, isolated per school by row-level security.

-- +goose Up

CREATE TABLE students (
    id                uuid PRIMARY KEY DEFAULT uuidv7(),
    school_id         uuid NOT NULL REFERENCES schools (id),
    admission_number  text NOT NULL,                  -- the school's own ID for the student
    first_name        text NOT NULL,
    middle_name       text NOT NULL DEFAULT '',
    last_name         text NOT NULL,
    date_of_birth     date NOT NULL,
    gender            text NOT NULL,
    status            text NOT NULL DEFAULT 'active',
    admission_date    date NOT NULL DEFAULT CURRENT_DATE,
    nhis_no           text NOT NULL DEFAULT '',       -- National Health Insurance Scheme number
    national_id       text NOT NULL DEFAULT '',       -- Ghana Card number, e.g. GHA-123456789-0
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),

    -- Admission numbers are unique within a school, not across schools.
    -- This index also serves every "WHERE school_id = ..." lookup.
    CONSTRAINT students_school_admission_number_key UNIQUE (school_id, admission_number),
    CONSTRAINT students_gender_valid CHECK (gender IN ('male', 'female')),
    CONSTRAINT students_status_valid
        CHECK (status IN ('active', 'graduated', 'withdrawn', 'suspended'))
);

-- Unique per school only. A global rule would break when a student transfers
-- schools, and a failed insert would reveal that the student is registered
-- at some other school.
CREATE UNIQUE INDEX students_school_national_id_key
    ON students (school_id, national_id) WHERE national_id <> '';
CREATE UNIQUE INDEX students_school_nhis_no_key
    ON students (school_id, nhis_no) WHERE nhis_no <> '';

CREATE TRIGGER students_set_updated_at
    BEFORE UPDATE ON students
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE students ENABLE ROW LEVEL SECURITY;
ALTER TABLE students FORCE ROW LEVEL SECURITY;

-- USING      : which existing rows the app can read, update, or delete.
-- WITH CHECK : which rows the app is allowed to write (insert/update into).
CREATE POLICY school_isolation ON students
    USING      (school_id = current_school_id())
    WITH CHECK (school_id = current_school_id());

-- No DELETE: student records are kept; use status 'withdrawn' instead.
-- UPDATE excludes school_id, so even buggy code cannot move a student to
-- another school.
GRANT SELECT, INSERT ON students TO school_app;
GRANT UPDATE (admission_number, first_name, middle_name, last_name, date_of_birth,
              gender, status, admission_date, nhis_no, national_id)
    ON students TO school_app;

-- +goose Down
DROP TABLE students;

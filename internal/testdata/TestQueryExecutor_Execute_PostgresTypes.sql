DROP TABLE IF EXISTS "column_type_test";
CREATE TABLE IF NOT EXISTS "column_type_test" (
    -- Numeric Types
    smallint_col        SMALLINT,
    integer_col         INTEGER,
    bigint_col          BIGINT,
    numeric_col         NUMERIC(10, 2),

    -- Character Types
    char_col            CHAR(10),
    varchar_col         VARCHAR(255),
    text_col            TEXT,

    -- Binary Data Type
    bytea_col           BYTEA,

    -- Date & Time Types
    date_col            DATE,
    timestamp_col       TIMESTAMP,
    timestamptz_col     TIMESTAMPTZ,

    -- Boolean Type
    boolean_col         BOOLEAN
);

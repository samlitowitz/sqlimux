DROP TABLE IF EXISTS `column_type_test`;
CREATE TABLE `column_type_test` (
     -- Numeric Types
    `col_tinyint`         TINYINT,
    `col_smallint`        SMALLINT,
    `col_mediumint`       MEDIUMINT,
    `col_int`             INT,
    `col_bigint`          BIGINT,
    `col_decimal`         DECIMAL(10,2),
    `col_float`           FLOAT,
    `col_double`          DOUBLE,
    `col_bit`             BIT(8),

    -- Date and Time Types
    `col_date`            DATE,
    `col_time`            TIME,
    `col_datetime`        DATETIME,
    `col_timestamp`       TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `col_year`            YEAR,

    -- String and Text Types
    `col_char`            CHAR(10),
    `col_varchar`         VARCHAR(255),
    `col_tinytext`        TINYTEXT,
    `col_text`            TEXT,
    `col_mediumtext`      MEDIUMTEXT,
    `col_longtext`        LONGTEXT,

    -- Binary Types
    `col_binary`          BINARY(10),
    `col_varbinary`       VARBINARY(255),
    `col_tinyblob`        TINYBLOB,
    `col_blob`            BLOB,
    `col_mediumblob`      MEDIUMBLOB,
    `col_longblob`        LONGBLOB,

    -- JSON & Miscellaneous Types
    `col_json`            JSON,
    `col_enum`            ENUM('value1', 'value2', 'value3'),
    `col_set`             SET('a', 'b', 'c')
);

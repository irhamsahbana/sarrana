CREATE TABLE IF NOT EXISTS timezones (
    id CHAR(26) PRIMARY KEY,
    country_id CHAR(26) NOT NULL,
    tz_identifier VARCHAR(255) NOT NULL,
    label VARCHAR(255) NOT NULL,
    gmt_offset VARCHAR(255) NOT NULL,

    FOREIGN KEY (country_id) REFERENCES countries(id)
);
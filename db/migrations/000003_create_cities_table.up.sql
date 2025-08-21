CREATE TABLE IF NOT EXISTS cities (
    old_id INTEGER UNIQUE NOT NULL,
    old_state_id INTEGER NOT NULL,
    old_country_id INTEGER NOT NULL,

    id CHAR(26) PRIMARY KEY,
    country_id CHAR(26), --country_id CHAR(26) NOT NULL,
    state_id CHAR(26), -- state_id CHAR(26) NOT NULL,
    name VARCHAR(255) NOT NULL,
    state_code varchar(255) NOT NULL,
    country_code char(2) NOT NULL,
    latitude decimal(10,8) NOT NULL,
    longitude decimal(11,8) NOT NULL,
    flag boolean NOT NULL DEFAULT true,
    wiki_data_id varchar(255),
    created_at timestamp WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (old_country_id) REFERENCES countries(old_id),
    FOREIGN KEY (old_state_id) REFERENCES states(old_id),
    FOREIGN KEY (country_id) REFERENCES countries(id),
    FOREIGN KEY (state_id) REFERENCES states(id)
);
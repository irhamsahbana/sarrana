CREATE TABLE IF NOT EXISTS user_details (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    city_id CHAR(26),
    phone_number VARCHAR(255),
    dob DATE,
    about TEXT,
    profile_picture_url TEXT,
    profile_picture_filename TEXT,
    subscribe_newsletter BOOLEAN DEFAULT FALSE NOT NULL,
    phone_number_verified_at TIMESTAMP WITH TIME ZONE,
    coordinates GEOGRAPHY(POINT, 4326) NOT NULL DEFAULT ST_GeomFromText('POINT(-75.7039630464162 45.42022655220129)', 4326),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (city_id) REFERENCES cities(id) ON DELETE CASCADE
);
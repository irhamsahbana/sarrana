CREATE TABLE IF NOT EXISTS user_details (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    city_id CHAR(26) NOT NULL,
    phone_number VARCHAR(255),
    dob DATE,
    about TEXT,
    profile_picture_url TEXT,
    profile_picture_filename TEXT,
    subscribe_newsletter BOOLEAN DEFAULT FALSE NOT NULL,
    phone_number_verified_at TIMESTAMP WITH TIME ZONE,

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (city_id) REFERENCES cities(id) ON DELETE CASCADE
);
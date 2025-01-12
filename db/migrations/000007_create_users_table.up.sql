CREATE TABLE IF NOT EXISTS users (
    id CHAR(26) PRIMARY KEY,
    role_id CHAR(26) NOT NULL,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    username VARCHAR(255),
    email VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL DEFAULT '',
    last_login TIMESTAMP WITH TIME ZONE,
    last_password_changes TIMESTAMP WITH TIME ZONE,
    email_verified_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,

    FOREIGN KEY (role_id) REFERENCES roles(id),
    CONSTRAINT users_email_role_id_key UNIQUE (email, role_id),
    CONSTRAINT users_username_role_id_key UNIQUE (username, role_id)
);
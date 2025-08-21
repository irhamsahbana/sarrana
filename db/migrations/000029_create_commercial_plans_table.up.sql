CREATE TABLE IF NOT EXISTS commercial_plans (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    price DECIMAL(19, 4) NOT NULL DEFAULT 0,
    credits INT NOT NULL DEFAULT 0,
    duration INT,
    is_static BOOLEAN,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- seed if commercial_plans table is empty

DO $$
BEGIN
    IF (SELECT COUNT(*) FROM commercial_plans) = 0 THEN
        INSERT INTO commercial_plans (id, name, price, credits, duration, is_static)
        VALUES
            ('01JD1WQ9WDPBSHNYS5626SCEVC', 'Custom Plan', 1.0000, 1, NULL, FALSE),
            ('01JD1WQ9WE0XHYHADNVAXY3MG0', 'Bronze Plan', 5.0000, 5, NULL, TRUE),
            ('01JD1WQ9WE3JZXVWARZRV9Y0KS', 'Silver Plan', 10.0000, 10, NULL, TRUE),
            ('01JD1WQ9WE4QB55E30WBFSEE41', 'Gold Plan', 30.0000, 30, NULL, TRUE),
            ('01JD1WQ9WE9KG7XFQETD7G59QX', '1 Month Publish', 10.0000, 10, 1, NULL),
            ('01JD1WQ9WEGR90ZZR6Q0YSSWRQ', '3 Months Publish', 15.0000, 15, 3, NULL),
            ('01JD1WQ9WENXAFM590P6Q0B3SG', '6 Months Publish', 30.0000, 30, 6, NULL);
    END IF;
END $$;
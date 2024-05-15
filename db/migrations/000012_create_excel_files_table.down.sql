DROP TABLE IF EXISTS excel_files;

DO $$
BEGIN
IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'status_enum') THEN
    DROP TYPE status_enum;
END IF;
END $$;

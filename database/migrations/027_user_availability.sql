-- Статус присутствия сотрудника; существующие записи считаются доступными.
ALTER TABLE users ADD COLUMN IF NOT EXISTS availability VARCHAR(16) NOT NULL DEFAULT 'available';
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_availability_check;
ALTER TABLE users ADD CONSTRAINT users_availability_check CHECK (availability IN ('available','busy','away'));

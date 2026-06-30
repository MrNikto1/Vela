-- Добавляем колонку avatar_url в таблицу users
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url TEXT NOT NULL DEFAULT '';

-- Обновляем профиль для возможности смены email (снимаем уникальность, если нужно)
-- ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_key;
-- (email остаётся уникальным, смена email будет проверять уникальность в коде)

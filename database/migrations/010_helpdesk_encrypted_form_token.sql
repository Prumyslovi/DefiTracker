BEGIN;

-- Текущий URL формы можно восстановить администратору после перезагрузки страницы.
-- В базе хранится только шифротекст; ключ выводится из неизменного JWT_SECRET.
ALTER TABLE helpdesk_submitters
    ADD COLUMN IF NOT EXISTS access_token_ciphertext BYTEA;

COMMIT;

UPDATE users SET email = NULL
WHERE id = '<older-duplicate-user-id>' AND email IS NOT NULL
RETURNING id, username, created_at::date AS created, email;

CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (email);

SELECT indexdef FROM pg_indexes WHERE indexname = 'users_email_key';

SELECT lower(email) AS email, count(*) AS accounts
FROM users WHERE email IS NOT NULL
GROUP BY lower(email) HAVING count(*) > 1;

SELECT id, username, created_at::date AS created, balance_minutes,
       password_hash IS NOT NULL AND password_hash <> '' AS has_pwd
FROM users WHERE email = '<duplicate-email>';

package postgres

import (
	"log"

	"github.com/jmoiron/sqlx"
)

var schema = []string{
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS auth_code VARCHAR(6)`,
	`ALTER TABLE users ALTER COLUMN auth_code TYPE VARCHAR(10)`,
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS auth_code_expires_at TIMESTAMPTZ`,
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified BOOLEAN DEFAULT true`,
	`ALTER TABLE users ALTER COLUMN email_verified SET DEFAULT false`,
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS telegram_link_token VARCHAR(64)`,
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS is_banned BOOLEAN DEFAULT FALSE`,
	`ALTER TABLE users ALTER COLUMN balance_minutes SET DEFAULT 120`,
	`ALTER TABLE messages ADD COLUMN IF NOT EXISTS reply_to_id INTEGER`,
	`ALTER TABLE messages ADD COLUMN IF NOT EXISTS reply_to_text TEXT`,
	`DROP INDEX IF EXISTS reviews_deal_id_key`,
	`CREATE UNIQUE INDEX IF NOT EXISTS reviews_deal_reviewer_key ON reviews (deal_id, reviewer_id)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (email)`,
	`UPDATE users SET phone_number = NULL WHERE phone_number = ''`,
	`ALTER TABLE messages ADD COLUMN IF NOT EXISTS is_edited BOOLEAN NOT NULL DEFAULT FALSE`,
	`ALTER TABLE messages ADD COLUMN IF NOT EXISTS reaction VARCHAR(16) NOT NULL DEFAULT ''`,
	`ALTER TABLE chat_preferences ADD COLUMN IF NOT EXISTS cleared_message_id INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE deals ADD COLUMN IF NOT EXISTS student_id UUID`,
	`ALTER TABLE deals ADD COLUMN IF NOT EXISTS teacher_id UUID`,
	`ALTER TABLE deals ADD COLUMN IF NOT EXISTS auto_close_at TIMESTAMPTZ`,
	`ALTER TABLE deals ADD COLUMN IF NOT EXISTS reminded_at TIMESTAMPTZ`,
	`UPDATE deals SET student_id = initiator_id, teacher_id = receiver_id WHERE student_id IS NULL`,
	`CREATE TABLE IF NOT EXISTS revoked_sessions (user_id UUID PRIMARY KEY, revoked_at TIMESTAMPTZ NOT NULL)`,
}

func EnsureSchema(db *sqlx.DB) {
	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			log.Printf("⚠️ Схема: не вдалося виконати %q: %v", stmt, err)
		}
	}
}

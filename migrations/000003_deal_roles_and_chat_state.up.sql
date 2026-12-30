ALTER TABLE public.messages ADD COLUMN IF NOT EXISTS is_edited BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE public.messages ADD COLUMN IF NOT EXISTS reaction VARCHAR(16) NOT NULL DEFAULT '';
ALTER TABLE public.chat_preferences ADD COLUMN IF NOT EXISTS cleared_message_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE public.deals ADD COLUMN IF NOT EXISTS student_id UUID;
ALTER TABLE public.deals ADD COLUMN IF NOT EXISTS teacher_id UUID;
ALTER TABLE public.deals ADD COLUMN IF NOT EXISTS auto_close_at TIMESTAMPTZ;
ALTER TABLE public.deals ADD COLUMN IF NOT EXISTS reminded_at TIMESTAMPTZ;
UPDATE public.deals SET student_id = initiator_id, teacher_id = receiver_id WHERE student_id IS NULL;
CREATE TABLE IF NOT EXISTS public.revoked_sessions (user_id UUID PRIMARY KEY, revoked_at TIMESTAMPTZ NOT NULL);

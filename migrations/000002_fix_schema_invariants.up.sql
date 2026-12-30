DROP INDEX IF EXISTS reviews_deal_id_key;
CREATE UNIQUE INDEX IF NOT EXISTS reviews_deal_reviewer_key ON public.reviews (deal_id, reviewer_id);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON public.users (email);

ALTER TABLE public.users ALTER COLUMN balance_minutes SET DEFAULT 120;

ALTER TABLE public.users ADD COLUMN IF NOT EXISTS is_banned boolean DEFAULT false;

ALTER TABLE public.messages ADD COLUMN IF NOT EXISTS reply_to_id integer;
ALTER TABLE public.messages ADD COLUMN IF NOT EXISTS reply_to_text text;

ALTER TABLE public.users ALTER COLUMN auth_code TYPE varchar(10);
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS auth_code_expires_at timestamptz;

ALTER TABLE public.users ADD COLUMN IF NOT EXISTS email_verified boolean DEFAULT true;
ALTER TABLE public.users ALTER COLUMN email_verified SET DEFAULT false;

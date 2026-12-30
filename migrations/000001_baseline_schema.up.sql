SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

CREATE TABLE public.certificates (
    id uuid NOT NULL,
    user_id uuid,
    type character varying(100),
    hours integer,
    ects_credits integer,
    issued_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE public.chat_preferences (
    user_id uuid NOT NULL,
    partner_id uuid NOT NULL,
    is_pinned boolean DEFAULT false,
    is_blocked boolean DEFAULT false
);

CREATE TABLE public.cities (
    id integer NOT NULL,
    name character varying(100) NOT NULL
);

CREATE SEQUENCE public.cities_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.cities_id_seq OWNED BY public.cities.id;

CREATE TABLE public.deals (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    order_id uuid,
    provider_id uuid,
    client_id uuid,
    duration_minutes integer,
    status character varying(20) DEFAULT 'CREATED'::character varying,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    skill_id integer,
    initiator_id uuid,
    receiver_id uuid,
    price integer DEFAULT 0,
    meeting_url text,
    scheduled_at timestamp without time zone,
    CONSTRAINT deals_duration_minutes_check CHECK ((duration_minutes > 0))
);

CREATE TABLE public.email_codes (
    email character varying(255) NOT NULL,
    code character varying(10),
    expires_at timestamp without time zone
);

CREATE TABLE public.global_news (
    id integer NOT NULL,
    user_id uuid,
    title character varying(255),
    content text,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);

CREATE SEQUENCE public.global_news_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.global_news_id_seq OWNED BY public.global_news.id;

CREATE TABLE public.messages (
    id integer NOT NULL,
    deal_id character varying(36) NOT NULL,
    sender_id character varying(36) NOT NULL,
    receiver_id character varying(36) NOT NULL,
    text text NOT NULL,
    created_at timestamp without time zone DEFAULT now(),
    is_read boolean DEFAULT false
);

CREATE SEQUENCE public.messages_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.messages_id_seq OWNED BY public.messages.id;

CREATE TABLE public.orders (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid,
    skill_id integer,
    order_type character varying(10) NOT NULL,
    description text,
    status character varying(20) DEFAULT 'ACTIVE'::character varying,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE public.reports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    reporter_id uuid,
    target_type character varying(50),
    target_id character varying(100),
    reason text,
    details text,
    status character varying(50) DEFAULT 'pending'::character varying,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE public.reviews (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    deal_id uuid,
    reviewer_id uuid,
    target_id uuid,
    score integer,
    comment text,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE public.schema_migrations (
    version bigint NOT NULL,
    dirty boolean NOT NULL
);

CREATE TABLE public.skills (
    id integer NOT NULL,
    user_id uuid,
    type character varying(50),
    title character varying(255),
    description text,
    price integer DEFAULT 60,
    is_active boolean DEFAULT true,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);

CREATE SEQUENCE public.skills_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.skills_id_seq OWNED BY public.skills.id;

CREATE TABLE public.transactions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    deal_id uuid,
    sender_id uuid,
    receiver_id uuid,
    amount_minutes integer NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT transactions_amount_minutes_check CHECK ((amount_minutes > 0))
);

CREATE TABLE public.user_achievements (
    user_id uuid NOT NULL,
    achievement_id character varying(100) NOT NULL
);

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    telegram_id bigint,
    username character varying(255),
    phone_number character varying(20),
    balance_minutes integer DEFAULT 240,
    rating numeric(3,2) DEFAULT 5.00,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    email character varying(255),
    full_name character varying(255),
    frozen_minutes integer DEFAULT 0,
    mentored_minutes integer DEFAULT 0,
    learned_minutes integer DEFAULT 0,
    role character varying(20) DEFAULT 'user'::character varying,
    bio text,
    avatar_url text,
    city_id integer,
    telegram_link_token character varying(100),
    password_hash text,
    birth_date date,
    auth_code character varying(6)
);

ALTER TABLE ONLY public.cities ALTER COLUMN id SET DEFAULT nextval('public.cities_id_seq'::regclass);

ALTER TABLE ONLY public.global_news ALTER COLUMN id SET DEFAULT nextval('public.global_news_id_seq'::regclass);

ALTER TABLE ONLY public.messages ALTER COLUMN id SET DEFAULT nextval('public.messages_id_seq'::regclass);

ALTER TABLE ONLY public.skills ALTER COLUMN id SET DEFAULT nextval('public.skills_id_seq'::regclass);

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.chat_preferences
    ADD CONSTRAINT chat_preferences_pkey PRIMARY KEY (user_id, partner_id);

ALTER TABLE ONLY public.cities
    ADD CONSTRAINT cities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.deals
    ADD CONSTRAINT deals_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.email_codes
    ADD CONSTRAINT email_codes_pkey PRIMARY KEY (email);

ALTER TABLE ONLY public.global_news
    ADD CONSTRAINT global_news_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.reports
    ADD CONSTRAINT reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.reviews
    ADD CONSTRAINT reviews_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);

ALTER TABLE ONLY public.skills
    ADD CONSTRAINT skills_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_achievements
    ADD CONSTRAINT user_achievements_pkey PRIMARY KEY (user_id, achievement_id);

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_phone_number_key UNIQUE (phone_number);

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_telegram_id_key UNIQUE (telegram_id);

CREATE INDEX idx_messages_deal_id ON public.messages USING btree (deal_id);

ALTER TABLE ONLY public.deals
    ADD CONSTRAINT deals_client_id_fkey FOREIGN KEY (client_id) REFERENCES public.users(id);

ALTER TABLE ONLY public.deals
    ADD CONSTRAINT deals_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id);

ALTER TABLE ONLY public.deals
    ADD CONSTRAINT deals_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES public.users(id);

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_skill_id_fkey FOREIGN KEY (skill_id) REFERENCES public.skills(id);

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_deal_id_fkey FOREIGN KEY (deal_id) REFERENCES public.deals(id);

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_receiver_id_fkey FOREIGN KEY (receiver_id) REFERENCES public.users(id);

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_sender_id_fkey FOREIGN KEY (sender_id) REFERENCES public.users(id);

GRANT ALL ON SCHEMA public TO cloudsqlsuperuser;


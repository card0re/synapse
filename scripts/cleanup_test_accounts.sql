BEGIN;

CREATE TEMP TABLE _victims ON COMMIT DROP AS
SELECT id FROM public.users WHERE email LIKE '%@example.com';

DELETE FROM public.messages
 WHERE sender_id   IN (SELECT id::text FROM _victims)
    OR receiver_id IN (SELECT id::text FROM _victims);

DELETE FROM public.reviews
 WHERE reviewer_id IN (SELECT id FROM _victims)
    OR target_id   IN (SELECT id FROM _victims);

DELETE FROM public.reports
 WHERE reporter_id IN (SELECT id FROM _victims)
    OR target_id   IN (SELECT id::text FROM _victims);

DELETE FROM public.deals
 WHERE initiator_id IN (SELECT id FROM _victims)
    OR receiver_id  IN (SELECT id FROM _victims)
    OR provider_id  IN (SELECT id FROM _victims)
    OR client_id    IN (SELECT id FROM _victims);

DELETE FROM public.transactions
 WHERE sender_id   IN (SELECT id FROM _victims)
    OR receiver_id IN (SELECT id FROM _victims);

DELETE FROM public.orders             WHERE user_id IN (SELECT id FROM _victims);
DELETE FROM public.skills             WHERE user_id IN (SELECT id FROM _victims);
DELETE FROM public.certificates       WHERE user_id IN (SELECT id FROM _victims);
DELETE FROM public.chat_preferences   WHERE user_id IN (SELECT id FROM _victims);
DELETE FROM public.user_achievements  WHERE user_id IN (SELECT id FROM _victims);
DELETE FROM public.global_news        WHERE user_id IN (SELECT id FROM _victims);

DELETE FROM public.email_codes WHERE email LIKE '%@example.com';

DELETE FROM public.users WHERE id IN (SELECT id FROM _victims);

SELECT count(*) AS remaining_test_users FROM public.users WHERE email LIKE '%@example.com';

COMMIT;

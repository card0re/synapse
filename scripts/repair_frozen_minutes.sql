UPDATE users u
SET balance_minutes = u.balance_minutes + u.frozen_minutes,
    frozen_minutes  = 0
WHERE u.frozen_minutes > 0
  AND NOT EXISTS (
      SELECT 1 FROM deals d
      WHERE d.initiator_id = u.id
        AND d.status IN ('pending', 'negotiating', 'accepted', 'cancel_requested', 'disputed')
  )
RETURNING id, username, balance_minutes AS new_balance, frozen_minutes AS new_frozen;

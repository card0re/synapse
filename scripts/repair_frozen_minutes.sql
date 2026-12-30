UPDATE users u
SET balance_minutes = u.balance_minutes + u.frozen_minutes,
    frozen_minutes  = 0
WHERE u.frozen_minutes > 0
  AND NOT EXISTS (
      SELECT 1 FROM deals d
      WHERE d.student_id = u.id
        AND (d.status IN ('accepted', 'cancel_requested', 'disputed')
             OR (d.status IN ('pending', 'negotiating') AND d.initiator_id = d.student_id))
  )
RETURNING id, username, balance_minutes AS new_balance, frozen_minutes AS new_frozen;

UPDATE tasks
SET priority = 2
WHERE id = 5
RETURNING id, title, status;
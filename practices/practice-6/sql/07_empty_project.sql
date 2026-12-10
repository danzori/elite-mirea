INSERT INTO projects (name)
VALUES
    ('Аналитика');

SELECT p.name, count(t.id) AS tasks_total
FROM projects AS p
LEFT JOIN tasks AS t
          ON t.project_id = p.id
WHERE p.name = 'Аналитика'
GROUP BY p.id, p.name;
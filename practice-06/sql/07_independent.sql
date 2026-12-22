BEGIN;

SELECT t.id, t.title, t.status, t.priority
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
WHERE p.name = 'Учебный бэкенд' AND t.status = 'new'
ORDER BY t.priority DESC, t.id ASC;

INSERT INTO projects (name) VALUES ('Аналитика');

SELECT p.name, COUNT(t.id) AS tasks_total
FROM projects AS p
LEFT JOIN tasks AS t ON t.project_id = p.id
GROUP BY p.id, p.name
ORDER BY p.name;

UPDATE tasks
SET status = 'done'
WHERE id = 2
RETURNING id, title, status;

ROLLBACK;

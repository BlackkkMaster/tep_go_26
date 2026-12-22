\set VERBOSITY verbose

INSERT INTO tasks (project_id, title, priority)
VALUES (999999, 'Несуществующий проект', 2);

INSERT INTO tasks (project_id, title, priority)
SELECT id, 'Недопустимый приоритет', 9
FROM projects
WHERE name = 'Учебный бэкенд';

INSERT INTO projects (name) VALUES ('   ');

DELETE FROM projects WHERE name = 'Учебный бэкенд';

INSERT INTO projects (name) VALUES ('Учебный бэкенд');

SELECT (SELECT COUNT(*) FROM projects) AS projects_total,
       (SELECT COUNT(*) FROM tasks) AS tasks_total;

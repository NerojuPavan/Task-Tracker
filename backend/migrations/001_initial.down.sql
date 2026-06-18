DROP TRIGGER IF EXISTS tasks_updated_at ON tasks;
DROP FUNCTION IF EXISTS update_updated_at();
DROP TABLE IF EXISTS saved_views;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS task_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS tasks;
DROP TYPE IF EXISTS task_priority;
DROP TYPE IF EXISTS task_status;

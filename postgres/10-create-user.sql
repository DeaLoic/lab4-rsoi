-- file: 10-create-user.sql
CREATE ROLE program WITH PASSWORD 'test';
ALTER ROLE program WITH LOGIN;
-- право создавать свои базы (сервисы создают базу автоматически, если её нет)
ALTER ROLE program WITH CREATEDB;
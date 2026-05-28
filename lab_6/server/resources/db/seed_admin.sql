-- Начальный администратор после полного дропа БД.
-- Выполнить ПОСЛЕ создания схемы (cmd/migrate / AutoMigrate), пока таблица users существует.
--
-- По умолчанию:
--   логин:  admin
--   email:  admin@local.dev
--   пароль: admin123
-- Обязательно смените пароль после первого входа.
--
-- password_hash — bcrypt (стоимость 10), соответствует паролю «admin123»
-- (как golang.org/x/crypto/bcrypt.GenerateFromPassword в internal/app/service/users.go).

INSERT INTO users (username, email, password_hash, role, img, is_active, comment, created_at, updated_at)
SELECT
  'admin',
  'admin@local.dev',
  $pwd$$2a$10$B..n9NRmW3fuXu4tgTLxVuIckYuk/CoVdy8WeZHNwYD46gjnZqWcq$pwd$,
  'admin',
  '',
  true,
  'Администратор платформы',
  NOW(),
  NOW()
WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = 'admin');

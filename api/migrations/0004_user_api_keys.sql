CREATE TABLE user_api_keys (
  id           INT AUTO_INCREMENT PRIMARY KEY,
  user_id      INT NOT NULL,
  provider     VARCHAR(50) NOT NULL DEFAULT 'anthropic',
  encrypted_key TEXT NOT NULL,
  created_at   DATETIME NOT NULL,
  updated_at   DATETIME NOT NULL,
  UNIQUE KEY uq_user_provider (user_id, provider)
);

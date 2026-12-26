ALTER TABLE contents
  ADD COLUMN preview_theme VARCHAR(24) NOT NULL DEFAULT 'default',
  ADD COLUMN code_theme VARCHAR(24) NOT NULL DEFAULT 'github';

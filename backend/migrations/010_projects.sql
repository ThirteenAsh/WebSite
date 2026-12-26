CREATE TABLE IF NOT EXISTS project_software (
  content_id BIGINT UNSIGNED PRIMARY KEY,
  tech_stack JSON NOT NULL,
  demo_url VARCHAR(1000) NOT NULL DEFAULT '',
  docs_url VARCHAR(1000) NOT NULL DEFAULT '',
  release_url VARCHAR(1000) NOT NULL DEFAULT '',
  FOREIGN KEY (content_id) REFERENCES contents(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS project_github (
  content_id BIGINT UNSIGNED PRIMARY KEY,
  repo_id BIGINT NULL UNIQUE,
  repo_full_name VARCHAR(255) NOT NULL DEFAULT '',
  repo_name VARCHAR(255) NOT NULL DEFAULT '',
  repo_description TEXT NOT NULL,
  repo_language VARCHAR(100) NOT NULL DEFAULT '',
  repo_url VARCHAR(1000) NOT NULL DEFAULT '',
  repo_updated_at DATETIME(6) NULL,
  repo_overrides JSON NULL,
  repo_sync_paused BOOLEAN NOT NULL DEFAULT FALSE,
  INDEX idx_repo_name (repo_full_name),
  FOREIGN KEY (content_id) REFERENCES project_software(content_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS project_video (
  content_id BIGINT UNSIGNED PRIMARY KEY,
  platform ENUM('bilibili') NOT NULL DEFAULT 'bilibili',
  video_id CHAR(12) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  page INT UNSIGNED NOT NULL DEFAULT 1,
  duration INT UNSIGNED NOT NULL DEFAULT 0,
  autoplay BOOLEAN NOT NULL DEFAULT FALSE,
  danmaku BOOLEAN NOT NULL DEFAULT FALSE,
  FOREIGN KEY (content_id) REFERENCES contents(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

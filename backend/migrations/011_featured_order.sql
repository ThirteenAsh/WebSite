ALTER TABLE contents
  ADD COLUMN featured_order INT NULL,
  ADD INDEX idx_featured_section (project_type, featured, status, featured_order, published_at DESC, id DESC);

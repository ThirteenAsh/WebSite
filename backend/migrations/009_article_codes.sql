ALTER TABLE contents
  ADD COLUMN article_code CHAR(17) CHARACTER SET ascii COLLATE ascii_bin NULL,
  ADD UNIQUE INDEX uq_contents_article_code (article_code);

package database

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
	"thirteenash/internal/config"
	"thirteenash/internal/repository"
	"thirteenash/migrations"
)

func TestSplitLegacyProjects(t *testing.T) {
	if os.Getenv("TEST_MYSQL") != "1" {
		t.Skip("requires temporary MySQL database")
	}
	name := "thirteenash_split_" + rand.Text()[:12]
	t.Setenv("DB_NAME", name)
	cfg, err := config.Load(filepath.Join("..", "..", ".env"))
	if err != nil {
		t.Fatal(err)
	}
	db, err := Open(cfg.Database, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	defer func() {
		if _, err := db.Exec("DROP DATABASE `" + name + "`"); err != nil {
			t.Error(err)
		}
	}()
	for _, schema := range []string{migrations.InitialSchema, migrations.RepoOverridesSchema, migrations.RepoSyncSchema, migrations.ArticleCodesSchema} {
		if err := executeSchema(db, schema); err != nil {
			t.Fatal(err)
		}
	}
	run := func(sql string) {
		t.Helper()
		if _, err := db.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	run(`INSERT INTO contents(id,kind,title,summary,body,images,tech_stack,repo_description,article_code,status,updated_at) VALUES
 (21,'project','软件','介绍','正文','[]','["Go","Vue"]','旧描述',NULL,'published','2023-02-01'),
 (22,'article','文章','','文章正文','[]','[]','','aG5km_Dq8Lx3-9Fp2','published','2023-02-01'),
 (23,'project','手工','','正文','[]','[]','',NULL,'draft','2023-02-01'),
 (24,'moment','','','日常','[]','null','',NULL,'published','2023-02-01')`)
	run(`UPDATE contents SET repo_id=987,repo_full_name='test/Legacy',repo_name='Legacy',repo_language='Go',repo_url='https://github.com/test/Legacy',repo_updated_at='2022-01-01',repo_sync_paused=1,repo_overrides='{"name":"自定义名称","language":""}',demo_url='https://example.com/demo',docs_url='https://example.com/docs',release_url='https://example.com/download',view_count=19,like_count=2,sort_order=32,featured=1,updated_at=updated_at WHERE id=21`)
	// Simulate an interrupted upgrade with a conflicting row. Refuse to drop the source.
	if err := executeSchema(db, migrations.ProjectsSchema); err != nil {
		t.Fatal(err)
	}
	run("INSERT INTO project_software(content_id,tech_stack) VALUES(21,'[]')")
	if Migrate(db) == nil {
		t.Fatal("conflicting copy accepted")
	}
	run("UPDATE contents SET updated_at=updated_at,tech_stack=tech_stack WHERE id=21")
	run("DELETE FROM project_software WHERE content_id=21")
	for range 2 {
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
		c, err := repository.ScanContent(db.QueryRow("SELECT " + repository.ContentColumns + repository.ContentFrom + "WHERE id=21"))
		if err != nil || c.ProjectType != "software" || c.RepoID == nil || *c.RepoID != 987 || len(c.TechStack) != 2 || c.RepoOverrides.Name == nil || *c.RepoOverrides.Name != "自定义名称" || !c.RepoSyncPaused || c.RepoDescription != "旧描述" || c.ViewCount != 19 || c.LikeCount != 2 || !c.Featured || c.SortOrder != 32 || c.UpdatedAt.Year() != 2023 || c.DocsURL != "https://example.com/docs" {
			t.Fatalf("legacy project: %+v %v", c, err)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM contents LEFT JOIN project_software s ON s.content_id=id WHERE
 (id=22 AND article_code='aG5km_Dq8Lx3-9Fp2' AND body='文章正文' AND s.content_id IS NULL)
 OR (id=23 AND status='draft' AND s.content_id=23)
 OR (id=24 AND body='日常' AND s.content_id IS NULL)`).Scan(&n); err != nil || n != 3 {
			t.Fatalf("legacy contents: %d %v", n, err)
		}
	}
}

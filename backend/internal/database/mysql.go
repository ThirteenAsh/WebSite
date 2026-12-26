// Package database manages the MySQL connection pool and schema initialization.
package database

import (
	"context"
	"database/sql"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"thirteenash/internal/config"
	"thirteenash/internal/repository"
	"thirteenash/migrations"
)

func Open(cfg config.Database, create bool) (*sql.DB, error) {
	c := mysql.NewConfig()
	c.User = cfg.User
	c.Passwd = cfg.Password
	c.Net = "tcp"
	c.Addr = net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	c.ParseTime = true
	c.Loc = time.UTC
	c.Timeout = 5 * time.Second
	c.ReadTimeout = 30 * time.Second
	c.WriteTimeout = 30 * time.Second
	c.Params = map[string]string{"charset": "utf8mb4", "time_zone": "'+00:00'"}
	if create {
		db, err := sql.Open("mysql", c.FormatDSN())
		if err != nil {
			return nil, err
		}
		_, err = db.Exec("CREATE DATABASE IF NOT EXISTS `" + cfg.Name + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
		db.Close()
		if err != nil {
			return nil, err
		}
	}
	c.DBName = cfg.Name
	db, err := sql.Open("mysql", c.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(cfg.MaxOpen)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(3 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Migrate(db *sql.DB) error {
	if err := executeSchema(db, migrations.InitialSchema); err != nil {
		return err
	}
	var count int
	var legacy bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='tech_stack')").Scan(&legacy); err != nil {
		return err
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='repo_overrides'`).Scan(&count); err != nil {
		return err
	}
	if legacy && count == 0 {
		if err := executeSchema(db, migrations.RepoOverridesSchema); err != nil {
			return err
		}
	}
	var labelLength int64
	if err := db.QueryRow(`SELECT CHARACTER_MAXIMUM_LENGTH FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='label'`).Scan(&labelLength); err != nil {
		return err
	}
	if labelLength < 1000 {
		if err := executeSchema(db, migrations.MultilineLabelsSchema); err != nil {
			return err
		}
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='uploads' AND column_name='content_id'`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if err := executeSchema(db, migrations.UploadGroupsSchema); err != nil {
			return err
		}
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='uploads' AND column_name='revision'`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if err := executeSchema(db, migrations.UploadRotationSchema); err != nil {
			return err
		}
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='repo_sync_paused'").Scan(&count); err != nil {
		return err
	}
	if legacy && count == 0 {
		if err := executeSchema(db, migrations.RepoSyncSchema); err != nil {
			return err
		}
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='hidden'").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if err := executeSchema(db, migrations.HiddenArticlesSchema); err != nil {
			return err
		}
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='article_code'").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if err := executeSchema(db, migrations.ArticleCodesSchema); err != nil {
			return err
		}
	}
	// Resume interrupted upgrades without changing existing links or edit timestamps.
	for {
		result, err := db.Exec("UPDATE contents SET article_code=" + repository.ArticleCodeSQL + ",updated_at=updated_at WHERE kind='article' AND article_code IS NULL LIMIT 1000")
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n < 1000 {
			break
		}
	}
	if err := executeSchema(db, migrations.AnalyticsSchema); err != nil {
		return err
	}
	if err := executeSchema(db, migrations.ProjectsSchema); err != nil {
		return err
	}
	if legacy {
		if err := splitProjects(db); err != nil {
			return err
		}
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='featured_order'").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if err := executeSchema(db, migrations.FeaturedOrderSchema); err != nil {
			return err
		}
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='preview_theme'").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if err := executeSchema(db, migrations.ArticleThemesSchema); err != nil {
			return err
		}
	}
	// Backfill only missing positions so retries never reset curated sections.
	_, err := db.Exec("UPDATE contents SET featured_order=sort_order,updated_at=updated_at WHERE kind='project' AND featured_order IS NULL")
	return err
}

func executeSchema(db *sql.DB, schema string) error {
	// 初始脚本不含存储过程或字符串分号，逐条执行不启用 multiStatements。
	var lines []string
	for _, line := range strings.Split(schema, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "--") {
			lines = append(lines, line)
		}
	}
	for _, statement := range strings.Split(strings.Join(lines, "\n"), ";") {
		if strings.TrimSpace(statement) != "" {
			if _, err := db.Exec(statement); err != nil {
				return err
			}
		}
	}
	return nil
}

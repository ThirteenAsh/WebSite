package repository

import (
	"context"
	"database/sql"
	"encoding/json"

	"thirteenash/internal/model"
)

// The letter prefix separates article codes from numeric project and moment IDs.
// Twelve random bytes encode to sixteen URL-safe characters without padding.
const ArticleCodeSQL = "CONCAT('a',REPLACE(REPLACE(TO_BASE64(RANDOM_BYTES(12)),'+','-'),'/','_'))"

const ContentFrom = " FROM contents LEFT JOIN project_software s ON s.content_id=contents.id LEFT JOIN project_github g ON g.content_id=contents.id LEFT JOIN project_video v ON v.content_id=contents.id "
const ContentColumns = `id,COALESCE(article_code,''),kind,label,title,summary,body,preview_theme,code_theme,cover_url,images,tech_stack,status,hidden,featured,sort_order,
 COALESCE(repo_sync_paused,0),repo_id,COALESCE(repo_full_name,''),COALESCE(repo_name,''),COALESCE(repo_description,''),COALESCE(repo_language,''),COALESCE(repo_url,''),repo_updated_at,repo_overrides,
 COALESCE(demo_url,''),COALESCE(docs_url,''),COALESCE(release_url,''),view_count,like_count,published_at,created_at,updated_at,
 COALESCE(project_type,''),COALESCE(video_id,''),COALESCE(v.page,1),COALESCE(duration,0),COALESCE(autoplay,0),COALESCE(danmaku,0)`

type scanner interface{ Scan(...any) error }

func ScanContent(row scanner) (model.Content, error) {
	var c model.Content
	var video model.Video
	var images, stack, overrides []byte
	err := row.Scan(&c.ID, &c.ArticleCode, &c.Kind, &c.Label, &c.Title, &c.Summary, &c.Body, &c.PreviewTheme, &c.CodeTheme, &c.CoverURL, &images, &stack, &c.Status, &c.Hidden, &c.Featured, &c.SortOrder, &c.RepoSyncPaused, &c.RepoID, &c.RepoFullName, &c.RepoName, &c.RepoDescription, &c.RepoLanguage, &c.RepoURL, &c.RepoUpdatedAt, &overrides, &c.DemoURL, &c.DocsURL, &c.ReleaseURL, &c.ViewCount, &c.LikeCount, &c.PublishedAt, &c.CreatedAt, &c.UpdatedAt, &c.ProjectType, &video.ID, &video.Page, &video.Duration, &video.Autoplay, &video.Danmaku)
	if err != nil {
		return c, err
	}
	if c.Kind != "article" {
		c.PreviewTheme, c.CodeTheme = "", ""
	}
	if err = json.Unmarshal(images, &c.Images); err != nil {
		return c, err
	}
	if c.ProjectType == "video" {
		c.Video = &video
	}
	if len(stack) > 0 {
		err = json.Unmarshal(stack, &c.TechStack)
	}
	if err != nil {
		return c, err
	}
	if len(overrides) > 0 {
		if err = json.Unmarshal(overrides, &c.RepoOverrides); err != nil {
			return c, err
		}
	}
	if c.Images == nil {
		c.Images = []string{}
	}
	if c.TechStack == nil {
		c.TechStack = []string{}
	}
	return c, nil
}

func InsertContent(ctx context.Context, tx *sql.Tx, c model.Content) (int64, error) {
	if c.Kind == "project" && c.ProjectType == "" {
		c.ProjectType = "software"
	}
	images, _ := json.Marshal(c.Images)
	result, err := tx.ExecContext(ctx, `INSERT INTO contents(kind,article_code,project_type,label,title,summary,body,cover_url,images,status,hidden,featured,sort_order,featured_order,published_at,preview_theme,code_theme)
 VALUES(?,IF(?='article',`+ArticleCodeSQL+`,NULL),NULLIF(?,''),?,?,?,?,?,?,?,?,?,?,IF(?='project',?,NULL),?,COALESCE(NULLIF(?,''),'default'),COALESCE(NULLIF(?,''),'github'))`, c.Kind, c.Kind, c.ProjectType, c.Label, c.Title, c.Summary, c.Body, c.CoverURL, images, c.Status, c.Hidden, c.Featured, c.SortOrder, c.Kind, c.SortOrder, c.PublishedAt, c.PreviewTheme, c.CodeTheme)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	if c.Kind == "project" {
		err = SaveProject(ctx, tx, id, c, true, true, true)
	}
	return id, err
}

// SaveProject runs inside the same transaction as the parent row. Omitted
// GitHub fields must survive saves by clients that only edit the body.
func SaveProject(ctx context.Context, tx *sql.Tx, id int64, c model.Content, source, paused, overrides bool) error {
	if v := c.Video; v != nil {
		_, err := tx.ExecContext(ctx, `INSERT INTO project_video(content_id,video_id,page,duration,autoplay,danmaku) VALUES(?,?,?,?,?,?)
 ON DUPLICATE KEY UPDATE video_id=?,page=?,duration=?,autoplay=?,danmaku=?`, id, v.ID, v.Page, v.Duration, v.Autoplay, v.Danmaku, v.ID, v.Page, v.Duration, v.Autoplay, v.Danmaku)
		return err
	}
	stack, _ := json.Marshal(c.TechStack)
	_, err := tx.ExecContext(ctx, `INSERT INTO project_software(content_id,tech_stack,demo_url,docs_url,release_url) VALUES(?,?,?,?,?)
 ON DUPLICATE KEY UPDATE tech_stack=?,demo_url=?,docs_url=?,release_url=?`, id, stack, c.DemoURL, c.DocsURL, c.ReleaseURL, stack, c.DemoURL, c.DocsURL, c.ReleaseURL)
	if err != nil || (!source && !paused && !overrides) {
		return err
	}
	if c.RepoID != nil || c.RepoFullName != "" || c.RepoSyncPaused || c.RepoOverrides != (model.RepoOverrides{}) {
		if _, err = tx.ExecContext(ctx, "INSERT INTO project_github(content_id,repo_description) VALUES(?,'') ON DUPLICATE KEY UPDATE content_id=content_id", id); err != nil {
			return err
		}
	}
	if source {
		if _, err = tx.ExecContext(ctx, `UPDATE project_github SET repo_id=?,repo_full_name=?,repo_name=?,repo_description=?,repo_language=?,repo_url=?,repo_updated_at=? WHERE content_id=?`, c.RepoID, c.RepoFullName, c.RepoName, c.RepoDescription, c.RepoLanguage, c.RepoURL, c.RepoUpdatedAt, id); err != nil {
			return err
		}
	}
	if paused {
		if _, err = tx.ExecContext(ctx, "UPDATE project_github SET repo_sync_paused=? WHERE content_id=?", c.RepoSyncPaused, id); err != nil {
			return err
		}
	}
	if overrides {
		raw, _ := json.Marshal(c.RepoOverrides)
		_, err = tx.ExecContext(ctx, "UPDATE project_github SET repo_overrides=? WHERE content_id=?", raw, id)
	}
	return err
}

func Settings(ctx context.Context, db *sql.DB) (model.SiteSettings, error) {
	s := model.DefaultSiteSettings()
	var raw []byte
	err := db.QueryRowContext(ctx, "SELECT payload FROM settings WHERE id=1").Scan(&raw)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(raw, &s)
	return s, err
}

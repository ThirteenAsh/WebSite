package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"thirteenash/internal/model"
	"thirteenash/internal/repository"
)

const featuredOrder = "featured_order ASC,published_at DESC,id DESC"
const projectOrder = "sort_order ASC,published_at DESC,id DESC"

// Rank only IDs before pagination. Software gets positions 1,2,4,5,...;
// videos get 3,6,9,... . Gaps disappear when one type runs out.
func mixedProjectQuery(from, clause string) string {
	return `WITH ranked AS (
  SELECT id,project_type,ROW_NUMBER() OVER (PARTITION BY project_type ORDER BY ` + projectOrder + `) AS seq
  ` + from + " WHERE " + clause + `
 ), positions AS (
  SELECT id AS item_id, IF(project_type='video',3*seq,seq+((seq-1) DIV 2)) AS slot
  FROM ranked ORDER BY slot LIMIT ? OFFSET ?
 )
 SELECT ` + repository.ContentColumns + repository.ContentFrom + `
 JOIN positions ON positions.item_id=contents.id ORDER BY positions.slot`
}

func (a *Server) publicSite(w http.ResponseWriter, r *http.Request) {
	s, e := a.settings(r.Context())
	if e != nil {
		serverError(w, e)
		return
	}
	var projects, articles, moments int
	e = a.db.QueryRowContext(r.Context(), `SELECT COALESCE(SUM(kind='project'),0),COALESCE(SUM(kind='article'),0),COALESCE(SUM(kind='moment'),0) FROM contents WHERE status='published' AND hidden=0`).Scan(&projects, &articles, &moments)
	if e != nil {
		serverError(w, e)
		return
	}
	jsonResponse(w, 200, map[string]any{"settings": s, "counts": map[string]int{"projects": projects, "articles": articles, "moments": moments, "writings": articles + moments}})
}

func (a *Server) listPublic(w http.ResponseWriter, r *http.Request) { a.listContents(w, r, false) }
func (a *Server) listAdmin(w http.ResponseWriter, r *http.Request)  { a.listContents(w, r, true) }
func (a *Server) listContents(w http.ResponseWriter, r *http.Request, admin bool) {
	where := []string{"1=1"}
	args := []any{}
	if !admin {
		where = append(where, "status='published'", "hidden=0")
	} else if status := r.URL.Query().Get("status"); status != "" {
		where = append(where, "status=?")
		args = append(args, status)
	}
	if kind := r.URL.Query().Get("kind"); kind != "" {
		if admin && kind == "article" {
			if hidden := r.URL.Query().Get("hidden"); hidden == "0" || hidden == "1" {
				where = append(where, "hidden=?")
				args = append(args, hidden == "1")
			}
		}
		if kind == "writing" {
			where = append(where, "kind IN ('article','moment')")
		} else {
			where = append(where, "kind=?")
			args = append(args, kind)
		}
	}
	if typ := r.URL.Query().Get("project_type"); typ != "" {
		if typ != "software" && typ != "video" {
			fail(w, 400, "作品类型无效")
			return
		}
		where = append(where, "kind='project' AND project_type=?")
		args = append(args, typ)
	}
	if r.URL.Query().Get("featured") == "1" {
		where = append(where, "featured=1 AND kind='project'")
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) > 100 {
		fail(w, 400, "搜索词最多 100 字")
		return
	}
	countFrom := " FROM contents "
	if q != "" {
		countFrom += "LEFT JOIN project_github g ON g.content_id=contents.id "
		pattern := "%" + strings.NewReplacer("=", "==", "%", "=%", "_", "=_").Replace(q) + "%"
		where = append(where, `(title LIKE ? ESCAPE '=' OR summary LIKE ? ESCAPE '=' OR body LIKE ? ESCAPE '=' OR COALESCE(JSON_UNQUOTE(JSON_EXTRACT(repo_overrides,'$.name')),repo_name) LIKE ? ESCAPE '=' OR COALESCE(JSON_UNQUOTE(JSON_EXTRACT(repo_overrides,'$.description')),repo_description) LIKE ? ESCAPE '=')`)
		for i := 0; i < 5; i++ {
			args = append(args, pattern)
		}
	}
	clause := strings.Join(where, " AND ")
	var total int
	if e := a.db.QueryRowContext(r.Context(), "SELECT COUNT(*)"+countFrom+"WHERE "+clause, args...).Scan(&total); e != nil {
		serverError(w, e)
		return
	}
	page := intQuery(r, "page", 1, 1, 1000000)
	limit := intQuery(r, "limit", 12, 1, 100)
	order := "published_at DESC,id DESC"
	if r.URL.Query().Get("featured") == "1" && r.URL.Query().Get("project_type") != "" {
		order = featuredOrder
	} else if r.URL.Query().Get("kind") == "project" {
		order = projectOrder
	} else if admin {
		order = "updated_at DESC,id DESC"
	}
	values := append(append([]any{}, args...), limit, (page-1)*limit)
	query := "SELECT " + repository.ContentColumns + repository.ContentFrom + "WHERE " + clause + " ORDER BY " + order + " LIMIT ? OFFSET ?"
	params := r.URL.Query()
	if !admin && params.Get("kind") == "project" && params.Get("project_type") == "" && params.Get("featured") != "1" {
		query = mixedProjectQuery(countFrom, clause)
	}
	rows, e := a.db.QueryContext(r.Context(), query, values...)
	if e != nil {
		serverError(w, e)
		return
	}
	defer rows.Close()
	items := []model.Content{}
	for rows.Next() {
		c, e := repository.ScanContent(rows)
		if e != nil {
			serverError(w, e)
			return
		}
		if c.Kind != "moment" {
			if !admin && c.Kind == "article" && r.URL.Query().Get("preview") == "1" {
				// 首页只取一段正文，完整正文仍通过详情接口读取。
				runes := []rune(c.Body)
				c.BodyPreview = string(runes[:min(len(runes), 2000)])
			}
			c.Body = ""
		}
		items = append(items, c)
	}
	if e = rows.Err(); e != nil {
		serverError(w, e)
		return
	}
	// 单独查询点赞，不在保持 rows 打开的情况下嵌套查询，避免小连接池死锁。
	rows.Close()
	if hash := visitorHash(r); hash != "" && !admin {
		for i := range items {
			var n int
			if e = a.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM content_likes WHERE content_id=? AND visitor_hash=?", items[i].ID, hash).Scan(&n); e != nil {
				serverError(w, e)
				return
			}
			items[i].Liked = n > 0
		}
	}
	jsonResponse(w, 200, map[string]any{"items": items, "total": total, "page": page, "limit": limit, "pages": (total + limit - 1) / limit})
}
func (a *Server) getPublic(w http.ResponseWriter, r *http.Request) { a.getContent(w, r, false) }
func (a *Server) getAdmin(w http.ResponseWriter, r *http.Request)  { a.getContent(w, r, true) }

var articleCodePattern = regexp.MustCompile(`^a[A-Za-z0-9_-]{16}$`)

func contentLookup(w http.ResponseWriter, r *http.Request, admin bool) (string, any) {
	key := r.PathValue("id")
	if !admin && articleCodePattern.MatchString(key) {
		return "article_code=? AND kind='article' AND status='published'", key
	}
	id, ok := contentID(w, r)
	if !ok {
		return "", nil
	}
	if admin {
		return "id=?", id
	}
	return "id=? AND kind<>'article' AND status='published'", id
}

func (a *Server) getContent(w http.ResponseWriter, r *http.Request, admin bool) {
	where, key := contentLookup(w, r, admin)
	if key == nil {
		return
	}
	query := "SELECT " + repository.ContentColumns + repository.ContentFrom + "WHERE " + where
	c, e := repository.ScanContent(a.db.QueryRowContext(r.Context(), query, key))
	if errors.Is(e, sql.ErrNoRows) {
		fail(w, 404, "内容不存在或尚未发布")
		return
	}
	if e != nil {
		serverError(w, e)
		return
	}
	if hash := visitorHash(r); hash != "" && !admin {
		var n int
		if e = a.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM content_likes WHERE content_id=? AND visitor_hash=?", c.ID, hash).Scan(&n); e != nil {
			serverError(w, e)
			return
		}
		c.Liked = n > 0
	}
	jsonResponse(w, 200, c)
}
func (a *Server) createContent(w http.ResponseWriter, r *http.Request) {
	var input contentInput
	if !decode(w, r, &input) {
		return
	}
	c := input.content()
	if e := validateContent(&c); e != nil {
		fail(w, 400, e.Error())
		return
	}
	if !a.resolveSource(w, r, input, &c) {
		return
	}
	a.uploadMu.Lock()
	defer a.uploadMu.Unlock()
	if c.Status == "published" && c.PublishedAt == nil {
		now := time.Now().UTC()
		c.PublishedAt = &now
	}
	if len(input.UploadIDs) > 1000 {
		fail(w, 400, "首次保存最多归类 1000 张图片")
		return
	}
	ctx := r.Context()
	tx, e := a.db.BeginTx(ctx, nil)
	if e != nil {
		serverError(w, e)
		return
	}
	defer tx.Rollback()
	if !sourceAvailable(w, r, tx, c, 0) {
		return
	}
	id, e := repository.InsertContent(ctx, tx, c)
	if e != nil {
		serverError(w, e)
		return
	}
	if len(input.UploadIDs) > 0 {
		args := []any{id}
		for _, uploadID := range input.UploadIDs {
			args = append(args, uploadID)
		}
		params := strings.Repeat("?,", len(input.UploadIDs)-1) + "?"
		if _, e = tx.ExecContext(ctx, "UPDATE uploads SET content_id=? WHERE content_id IS NULL AND id IN ("+params+")", args...); e != nil {
			serverError(w, e)
			return
		}
	}
	if e = tx.Commit(); e != nil {
		serverError(w, e)
		return
	}
	jsonResponse(w, 201, map[string]int64{"id": id})
}
func (a *Server) updateContent(w http.ResponseWriter, r *http.Request) {
	id, ok := contentID(w, r)
	if !ok {
		return
	}
	var input contentInput
	if !decode(w, r, &input) {
		return
	}
	c := input.content()
	if e := validateContent(&c); e != nil {
		fail(w, 400, e.Error())
		return
	}
	if !a.resolveSource(w, r, input, &c) {
		return
	}
	a.uploadMu.Lock()
	defer a.uploadMu.Unlock()
	tx, e := a.db.BeginTx(r.Context(), nil)
	if e != nil {
		serverError(w, e)
		return
	}
	defer tx.Rollback()
	var kind, projectType string
	var published *time.Time
	e = tx.QueryRowContext(r.Context(), "SELECT kind,COALESCE(project_type,''),published_at FROM contents WHERE id=? FOR UPDATE", id).Scan(&kind, &projectType, &published)
	if errors.Is(e, sql.ErrNoRows) {
		fail(w, 404, "内容不存在")
		return
	}
	if e != nil {
		serverError(w, e)
		return
	}
	if kind != c.Kind || projectType != c.ProjectType {
		fail(w, 400, "已有内容不能更改形式，请新建内容")
		return
	}
	if kind == "project" {
		if input.RepoSource != nil && !sourceAvailable(w, r, tx, c, id) {
			return
		}
		if e = repository.SaveProject(r.Context(), tx, id, c, input.RepoSource != nil, input.RepoSyncPaused != nil, input.RepoOverrides != nil); e != nil {
			serverError(w, e)
			return
		}
	}
	if c.PublishedAt != nil {
		published = c.PublishedAt
	}
	if c.Status == "published" && published == nil {
		now := time.Now().UTC()
		published = &now
	}
	images, _ := json.Marshal(c.Images)
	_, e = tx.ExecContext(r.Context(), `UPDATE contents SET label=?,title=?,summary=?,body=?,
 preview_theme=COALESCE(NULLIF(?,''),preview_theme),code_theme=COALESCE(NULLIF(?,''),code_theme),
 cover_url=?,images=?,status=?,hidden=?,featured=?,sort_order=?,published_at=?,updated_at=UTC_TIMESTAMP(6) WHERE id=?`, c.Label, c.Title, c.Summary, c.Body, c.PreviewTheme, c.CodeTheme, c.CoverURL, images, c.Status, c.Hidden, c.Featured, c.SortOrder, published, id)
	if e != nil {
		serverError(w, e)
		return
	}
	if e = tx.Commit(); e != nil {
		serverError(w, e)
		return
	}
	jsonResponse(w, 200, map[string]int64{"id": id})
}
func (a *Server) deleteContent(w http.ResponseWriter, r *http.Request) {
	id, ok := contentID(w, r)
	if !ok {
		return
	}
	result, e := a.db.ExecContext(r.Context(), "DELETE FROM contents WHERE id=?", id)
	if e != nil {
		serverError(w, e)
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(w, 404, "内容不存在")
		return
	}
	jsonResponse(w, 200, map[string]bool{"ok": true})
}

func (a *Server) recordView(w http.ResponseWriter, r *http.Request) {
	where, key := contentLookup(w, r, false)
	if key == nil {
		return
	}
	hash := a.withVisitor(w, r)
	tx, e := a.db.BeginTx(r.Context(), nil)
	if e != nil {
		serverError(w, e)
		return
	}
	defer tx.Rollback()
	var id, count int64
	e = tx.QueryRowContext(r.Context(), "SELECT id,view_count FROM contents WHERE "+where+" FOR UPDATE", key).Scan(&id, &count)
	if errors.Is(e, sql.ErrNoRows) {
		fail(w, 404, "内容不存在")
		return
	}
	if e != nil {
		serverError(w, e)
		return
	}
	var last time.Time
	e = tx.QueryRowContext(r.Context(), "SELECT last_view_at FROM content_views WHERE content_id=? AND visitor_hash=?", id, hash).Scan(&last)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		serverError(w, e)
		return
	}
	counted := e != nil || time.Since(last) >= 30*time.Minute
	if counted {
		if _, e = tx.ExecContext(r.Context(), "INSERT INTO content_views(content_id,visitor_hash,last_view_at) VALUES(?,?,UTC_TIMESTAMP(6)) ON DUPLICATE KEY UPDATE last_view_at=UTC_TIMESTAMP(6)", id, hash); e != nil {
			serverError(w, e)
			return
		}
		if _, e = tx.ExecContext(r.Context(), "UPDATE contents SET view_count=view_count+1,updated_at=updated_at WHERE id=?", id); e != nil {
			serverError(w, e)
			return
		}
		count++
	}
	if e = tx.Commit(); e != nil {
		serverError(w, e)
		return
	}
	jsonResponse(w, 200, map[string]any{"view_count": count, "counted": counted})
}
func (a *Server) setLike(w http.ResponseWriter, r *http.Request) {
	where, key := contentLookup(w, r, false)
	if key == nil {
		return
	}
	var body struct {
		Liked *bool `json:"liked"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.Liked == nil {
		fail(w, 400, "缺少 liked 字段")
		return
	}
	hash := a.withVisitor(w, r)
	tx, e := a.db.BeginTx(r.Context(), nil)
	if e != nil {
		serverError(w, e)
		return
	}
	defer tx.Rollback()
	var id, count int64
	e = tx.QueryRowContext(r.Context(), "SELECT id,like_count FROM contents WHERE "+where+" FOR UPDATE", key).Scan(&id, &count)
	if errors.Is(e, sql.ErrNoRows) {
		fail(w, 404, "内容不存在")
		return
	}
	if e != nil {
		serverError(w, e)
		return
	}
	var result sql.Result
	if *body.Liked {
		result, e = tx.ExecContext(r.Context(), "INSERT IGNORE INTO content_likes(content_id,visitor_hash) VALUES(?,?)", id, hash)
	} else {
		result, e = tx.ExecContext(r.Context(), "DELETE FROM content_likes WHERE content_id=? AND visitor_hash=?", id, hash)
	}
	if e != nil {
		serverError(w, e)
		return
	}
	n, _ := result.RowsAffected()
	if n > 0 {
		if *body.Liked {
			count++
		} else if count > 0 {
			count--
		}
		if _, e = tx.ExecContext(r.Context(), "UPDATE contents SET like_count=?,updated_at=updated_at WHERE id=?", count, id); e != nil {
			serverError(w, e)
			return
		}
	}
	if e = tx.Commit(); e != nil {
		serverError(w, e)
		return
	}
	jsonResponse(w, 200, map[string]any{"liked": *body.Liked, "like_count": count})
}

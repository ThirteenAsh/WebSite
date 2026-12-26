package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/image/webp"

	"thirteenash/internal/bootstrap"
	"thirteenash/internal/config"
	"thirteenash/internal/database"
	"thirteenash/internal/github"
	"thirteenash/internal/model"
	"thirteenash/internal/repository"
)

// 显式设置 TEST_MYSQL=1 才运行真实数据库测试。只创建和清理随机命名的测试库。
func TestIntegration(t *testing.T) {
	if os.Getenv("TEST_MYSQL") != "1" {
		t.Skip("设置 TEST_MYSQL=1，使用 .env 连接独立的临时测试库")
	}
	dbName := "thirteenash_test_" + randomToken()[:12]
	t.Setenv("DB_NAME", dbName)
	cfg, e := config.Load(filepath.Join("..", "..", ".env"))
	if e != nil {
		t.Fatal(e)
	}
	db, e := database.Open(cfg.Database, true)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		_, err := db.Exec("DROP DATABASE `" + dbName + "`")
		if err != nil {
			t.Errorf("清理临时测试库: %v", err)
		}
		db.Close()
	})
	if e = database.Migrate(db); e != nil {
		t.Fatal(e)
	}
	if e = database.Migrate(db); e != nil {
		t.Fatalf("SQL 重复执行: %v", e)
	}
	if e = bootstrap.SeedDefaults(db); e != nil {
		t.Fatal(e)
	}
	if e = bootstrap.SeedDefaults(db); e != nil {
		t.Fatal(e)
	}
	var seedCount int
	if e = db.QueryRow("SELECT COUNT(*) FROM contents").Scan(&seedCount); e != nil || seedCount != 4 {
		t.Fatalf("迁入应为4个项目，实际 %d: %v", seedCount, e)
	}
	// 模拟已有站点升级：旧作品没有自定义字段，升级后仍应使用原始仓库信息。
	var legacyLabel string
	if e = db.QueryRow("SELECT label FROM contents ORDER BY id LIMIT 1").Scan(&legacyLabel); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("ALTER TABLE contents MODIFY COLUMN label VARCHAR(40) NOT NULL DEFAULT ''"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if e = database.Migrate(db); e != nil {
			t.Fatalf("已有数据库升级: %v", e)
		}
	}
	legacy, e := repository.ScanContent(db.QueryRow("SELECT " + repository.ContentColumns + repository.ContentFrom + "ORDER BY id LIMIT 1"))
	if e != nil || legacy.RepoName != "key-switch" || legacy.RepoOverrides.Name != nil || legacy.Label != legacyLabel {
		t.Fatalf("升级改变了旧作品: %+v %v", legacy, e)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("test-password-2026"), bcrypt.MinCost)
	if _, e = db.Exec("INSERT INTO admins(username,password_hash) VALUES('tester',?)", hash); e != nil {
		t.Fatal(e)
	}
	loc, _ := time.LoadLocation("Asia/Shanghai")
	app := New(db, config.Server{UploadDir: t.TempDir(), FrontendDir: t.TempDir(), Location: loc, SyncHour: 4}, github.NewClient(""))
	githubServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		repo := github.Repository{ID: 999001, Name: "fixture-repo", FullName: "fixture/fixture-repo", Description: "来自同步的仓库描述", Language: "Go", HTMLURL: "https://github.com/fixture/fixture-repo"}
		now := time.Now().UTC()
		repo.PushedAt = &now
		if strings.HasPrefix(r.URL.Path, "/users/") {
			_ = json.NewEncoder(w).Encode([]github.Repository{repo})
			return
		}
		if r.URL.Path == "/repos/fixture/other" {
			repo.ID = 999002
			repo.Name = "other"
			repo.FullName = "fixture/other"
			repo.HTMLURL = "https://github.com/fixture/other"
			_ = json.NewEncoder(w).Encode(repo)
			return
		}
		if r.URL.Path == "/repos/fixture/fixture-repo" {
			_ = json.NewEncoder(w).Encode(repo)
			return
		}
		http.NotFound(w, r)
	}))
	defer githubServer.Close()
	app.github.BaseURL = githubServer.URL
	server := httptest.NewServer(app.Handler())
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	admin := &http.Client{Jar: jar}
	visitorJar, _ := cookiejar.New(nil)
	visitor := &http.Client{Jar: visitorJar}
	csrf := ""
	request := func(client *http.Client, method, path string, body any, want int, token string) []byte {
		t.Helper()
		var reader io.Reader
		if body != nil {
			raw, _ := json.Marshal(body)
			reader = bytes.NewReader(raw)
		}
		req, err := http.NewRequest(method, server.URL+path, reader)
		if err != nil {
			t.Fatal(err)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("X-CSRF-Token", token)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != want {
			t.Fatalf("%s %s: HTTP %d want %d: %s", method, path, resp.StatusCode, want, raw)
		}
		if resp.Header.Get("X-Robots-Tag") != "noindex, nofollow, noarchive" {
			t.Error("缺少禁止收录响应头")
		}
		return raw
	}
	publicContentPath := func(id int64) string {
		t.Helper()
		var key string
		if err := db.QueryRow("SELECT COALESCE(article_code,CAST(id AS CHAR)) FROM contents WHERE id=?", id).Scan(&key); err != nil {
			t.Fatal(err)
		}
		return "/api/contents/" + key
	}
	var contentID int64
	var articlePath string
	t.Run("认证及跨站请求", func(t *testing.T) {
		request(admin, "GET", "/api/admin/contents", nil, 401, "")
		request(visitor, "PUT", "/api/admin/projects/order", map[string]any{"ids": []int64{1, 2}}, 401, "")
		request(admin, "POST", "/api/admin/login", map[string]string{"username": "tester", "password": "wrong"}, 401, "")
		raw := request(admin, "POST", "/api/admin/login", map[string]string{"username": "tester", "password": "test-password-2026"}, 200, "")
		var result map[string]string
		_ = json.Unmarshal(raw, &result)
		csrf = result["csrf_token"]
		if csrf == "" {
			t.Fatal("缺少CSRF token")
		}
		request(admin, "POST", "/api/admin/contents", map[string]any{}, 403, "")
		request(admin, "PUT", "/api/admin/projects/order", map[string]any{"ids": []int64{1, 2}}, 403, "")
		req, _ := http.NewRequest("POST", server.URL+"/api/visitor", nil)
		req.Header.Set("Origin", "https://evil.example")
		resp, e := visitor.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != 403 {
			t.Error("跨站请求未被拒绝")
		}
		request(visitor, "POST", "/api/visitor", nil, 200, "")
	})
	t.Run("时间线保存顺序与清空", func(t *testing.T) {
		const path = "/api/admin/timeline"
		entries := []timelineEntry{
			{Period: "2020", Title: "近况", Body: "第一行\n第二行", First: "/avatar.jpg", Second: "/timeline/hills.svg"},
			{Period: "2006", Title: "过去"},
		}
		request(visitor, "PUT", path, entries, 401, "")
		request(admin, "PUT", path, entries, 403, "")
		legacy, _ := json.Marshal(entries)
		if _, err := db.Exec("INSERT INTO settings(id,payload) VALUES(?,?)", timelineSettingsID, legacy); err != nil {
			t.Fatal(err)
		}
		var old timelinePage
		if err := json.Unmarshal(request(visitor, "GET", "/api/timeline", nil, 200, ""), &old); err != nil || old.FilmEnabled || old.Heading != "时间线" || old.TitleFirst != "PIECES OF" || old.TitleSecond != "MY TIMELINE" || old.ScrollHint != "向下滚动" || !slices.Equal(old.Entries, entries) {
			t.Fatal("未兼容旧版时间线")
		}
		request(admin, "PUT", path, timelinePage{Entries: []timelineEntry{{Period: "时间", Title: "标题", First: "//example.com"}}}, 400, csrf)
		request(admin, "PUT", path, timelinePage{Heading: strings.Repeat("字", 21), Entries: entries}, 400, csrf)
		request(admin, "PUT", path, timelinePage{TitleFirst: strings.Repeat("字", 25), Entries: entries}, 400, csrf)
		for _, want := range [][]timelineEntry{entries, {entries[1], entries[0]}, {}} {
			page := timelinePage{TitleFirst: "OUR", TitleSecond: "STORIES", ScrollHint: "继续", FilmEnabled: len(want) > 0, Heading: "回忆", Description: "我的故事", Entries: want}
			request(admin, "PUT", path, page, 200, csrf)
			var got timelinePage
			raw := request(visitor, "GET", "/api/timeline", nil, 200, "")
			if err := json.Unmarshal(raw, &got); err != nil || got.TitleFirst != page.TitleFirst || got.TitleSecond != page.TitleSecond || got.ScrollHint != page.ScrollHint || got.FilmEnabled != page.FilmEnabled || got.Heading != page.Heading || got.Description != page.Description || got.Entries == nil || !slices.Equal(got.Entries, want) {
				t.Fatalf("时间线读取错误: %s, %v", raw, err)
			}
		}
	})
	t.Run("首页两类精选与作品总表独立排序", func(t *testing.T) {
		var ids []int64
		for i, typ := range []string{"software", "video", "software", "video", "software", "software", "software"} {
			c := model.Content{Kind: "project", Title: fmt.Sprintf("独立顺序%d", i), Status: "published", Featured: i < 4, ProjectType: typ, SortOrder: 40 + i}
			if typ == "video" {
				c.Video = &model.Video{ID: "BV1B7411m7LV", Page: i + 1}
			}
			var saved model.Content
			if err := json.Unmarshal(request(admin, "POST", "/api/admin/contents", c, 201, csrf), &saved); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, saved.ID)
			defer request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", saved.ID), nil, 200, csrf)
		}
		check := func(query string, want ...int64) {
			t.Helper()
			var page struct{ Items []model.Content }
			if err := json.Unmarshal(request(visitor, "GET", "/api/contents?kind=project&q=独立顺序"+query, nil, 200, ""), &page); err != nil {
				t.Fatal(err)
			}
			var got []int64
			for _, c := range page.Items {
				got = append(got, c.ID)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("%s: %v, want %v", query, got, want)
			}
		}
		reorder := func(typ string, a, b int64, status int) {
			request(admin, "PUT", "/api/admin/projects/order", map[string]any{"ids": []int64{a, b}, "featured_type": typ}, status, csrf)
		}
		software, video := "&featured=1&project_type=software", "&featured=1&project_type=video"
		reorder("software", ids[2], ids[0], 200)
		check(video, ids[1], ids[3])
		reorder("video", ids[3], ids[1], 200)
		reorder("video", ids[2], ids[3], 404)
		check("", ids[0], ids[2], ids[1], ids[4], ids[5], ids[3], ids[6])
		check("&limit=4&page=1", ids[0], ids[2], ids[1], ids[4])
		check("&limit=4&page=2", ids[5], ids[3], ids[6])
		check("&project_type=software", ids[0], ids[2], ids[4], ids[5], ids[6])
		check("&project_type=video", ids[1], ids[3])
		reorder("", ids[3], ids[0], 200)
		check(software, ids[2], ids[0])
		check(video, ids[3], ids[1])
	})
	t.Run("视频作品发布、筛选、更新与级联删除", func(t *testing.T) {
		c := model.Content{Kind: "project", ProjectType: "video", Title: "短片", Status: "draft", Video: &model.Video{ID: "BV1B7411m7LV", Page: 2, Duration: 88, Danmaku: true}}
		var saved model.Content
		if err := json.Unmarshal(request(admin, "POST", "/api/admin/contents", c, 201, csrf), &saved); err != nil {
			t.Fatal(err)
		}
		path := fmt.Sprintf("/api/admin/contents/%d", saved.ID)
		public := publicContentPath(saved.ID)
		request(visitor, "GET", public, nil, 404, "")
		c.Video.ID = "https://bad/"
		request(admin, "PUT", path, c, 400, csrf)
		c.Video.ID = "BV1B7411m7LV"
		c.Video.Page = 3
		date := time.Date(2020, 12, 26, 8, 30, 0, 0, time.FixedZone("CST", 8*3600))
		c.PublishedAt = &date
		c.Status = "published"
		request(admin, "PUT", path, c, 200, csrf)
		var got model.Content
		if err := json.Unmarshal(request(visitor, "GET", public, nil, 200, ""), &got); err != nil || got.Video == nil || *got.Video != *c.Video || got.ProjectType != "video" || got.PublishedAt == nil || !got.PublishedAt.Equal(date) {
			t.Fatalf("视频更新失败 %+v %v", got, err)
		}
		for typ, want := range map[string]int{"software": 4, "video": 1} {
			var list struct{ Total int }
			if err := json.Unmarshal(request(visitor, "GET", "/api/contents?kind=project&project_type="+typ, nil, 200, ""), &list); err != nil || list.Total != want {
				t.Fatalf("筛选 %s: %+v %v", typ, list, err)
			}
		}
		c.Video = nil
		c.ProjectType = "software"
		request(admin, "PUT", path, c, 400, csrf)
		request(admin, "DELETE", path, nil, 200, csrf)
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM project_video WHERE content_id=?", saved.ID).Scan(&n); err != nil || n != 0 {
			t.Fatal("视频未级联清理", err)
		}
	})
	t.Run("修改文章和日常发布时间", func(t *testing.T) {
		for _, kind := range []string{"article", "moment"} {
			input := map[string]any{"kind": kind, "title": "日期", "body": "日期测试", "status": "published", "published_at": "2020-01-02T02:30:00+08:00"}
			var result map[string]int64
			if err := json.Unmarshal(request(admin, "POST", "/api/admin/contents", input, 201, csrf), &result); err != nil {
				t.Fatal(err)
			}
			path := fmt.Sprintf("/api/admin/contents/%d", result["id"])
			for _, want := range []string{"2020-01-01T18:30:00Z", "2022-06-02T04:00:00Z"} {
				var got model.Content
				if err := json.Unmarshal(request(admin, "GET", path, nil, 200, csrf), &got); err != nil || got.PublishedAt == nil || got.PublishedAt.UTC().Format(time.RFC3339) != want {
					t.Fatalf("错误发布时间 %+v %v", got.PublishedAt, err)
				}
				input["published_at"] = "2022-06-02T04:00:00Z"
				request(admin, "PUT", path, input, 200, csrf)
			}
			request(admin, "DELETE", path, nil, 200, csrf)
		}
	})
	t.Run("已发布文章升级后按短码唯一索引查询", func(t *testing.T) {
		var saved struct{ ID int64 }
		input := model.Content{Kind: "article", Title: "旧文章", Body: "升级测试", Status: "published", Hidden: true}
		if err := json.Unmarshal(request(admin, "POST", "/api/admin/contents", input, 201, csrf), &saved); err != nil {
			t.Fatal(err)
		}
		defer request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", saved.ID), nil, 200, csrf)
		if _, err := db.Exec("ALTER TABLE contents DROP COLUMN article_code"); err != nil {
			t.Fatal(err)
		}
		if err := database.Migrate(db); err != nil {
			t.Fatal(err)
		}
		path := publicContentPath(saved.ID)
		if err := database.Migrate(db); err != nil {
			t.Fatal(err)
		}
		key := strings.TrimPrefix(path, "/api/contents/")
		if !articleCodePattern.MatchString(key) || path != publicContentPath(saved.ID) {
			t.Fatal("文章短码迁移异常")
		}
		request(visitor, "GET", path, nil, 200, "")
		request(visitor, "GET", fmt.Sprintf("/api/contents/%d", saved.ID), nil, 404, "")
		var plan string
		if err := db.QueryRow("EXPLAIN FORMAT=JSON SELECT id FROM contents WHERE article_code=? AND kind='article' AND status='published'", key).Scan(&plan); err != nil {
			t.Fatal(err)
		}
		var explain struct {
			Query struct {
				Table struct{ Key string } `json:"table"`
			} `json:"query_block"`
		}
		if err := json.Unmarshal([]byte(plan), &explain); err != nil || explain.Query.Table.Key != "uq_contents_article_code" {
			t.Fatalf("短码查询未使用唯一索引: %s", plan)
		}
	})
	t.Run("草稿发布搜索和撤回", func(t *testing.T) {
		c := model.Content{Kind: "article", Title: "集成验收技术笔记", Summary: "中文摘要", Body: "## 本文关键词\n\n中文检索和100%覆盖\n\n```go\nfmt.Println(42)\n```", Status: "draft", Images: []string{}, TechStack: []string{}}
		// Vue 新建内容时系统日期为空；写入 DTO 必须忽略这些只读字段。
		encoded, _ := json.Marshal(c)
		var createBody map[string]any
		_ = json.Unmarshal(encoded, &createBody)
		createBody["created_at"] = ""
		createBody["updated_at"] = ""
		createBody["preview_theme"], createBody["code_theme"] = "vuepress", "atom"
		raw := request(admin, "POST", "/api/admin/contents", createBody, 201, csrf)
		var saved map[string]int64
		_ = json.Unmarshal(raw, &saved)
		contentID = saved["id"]
		var draft model.Content
		draftURL := fmt.Sprintf("/api/admin/contents/%d", contentID)
		if err := json.Unmarshal(request(admin, "GET", draftURL, nil, 200, csrf), &draft); err != nil || draft.PreviewTheme != "vuepress" || draft.CodeTheme != "atom" {
			t.Fatal("草稿主题未保存", err)
		}
		c.PreviewTheme = "unknown"
		request(admin, "PUT", draftURL, c, 400, csrf)
		c.PreviewTheme = "cyanosis"
		articlePath = publicContentPath(contentID)
		path := articlePath
		request(visitor, "GET", path, nil, 404, "")
		request(visitor, "POST", path+"/view", nil, 404, "")
		request(visitor, "PUT", path+"/like", map[string]bool{"liked": true}, 404, "")
		raw = request(visitor, "GET", "/api/contents?q=集成验收", nil, 200, "")
		if !strings.Contains(string(raw), `"total":0`) {
			t.Fatal("草稿泄漏到搜索结果")
		}
		c.Status = "published"
		request(admin, "PUT", fmt.Sprintf("/api/admin/contents/%d", contentID), c, 200, csrf)
		raw = request(visitor, "GET", path, nil, 200, "")
		var publishedArticle model.Content
		if err := json.Unmarshal(raw, &publishedArticle); err != nil || publishedArticle.PreviewTheme != "cyanosis" || publishedArticle.CodeTheme != "atom" {
			t.Fatal("发布时应更新正文主题并保留未提交的代码主题", err)
		}
		if !strings.Contains(string(raw), "中文检索") {
			t.Fatal("正文丢失")
		}
		adminPath := fmt.Sprintf("/api/admin/contents/%d", contentID)
		request(visitor, "GET", fmt.Sprintf("/api/contents/%d", contentID), nil, 404, "")
		request(visitor, "POST", fmt.Sprintf("/api/contents/%d/view", contentID), nil, 404, "")
		request(visitor, "PUT", fmt.Sprintf("/api/contents/%d/like", contentID), map[string]bool{"liked": true}, 404, "")
		c.Hidden = true
		request(admin, "PUT", adminPath, c, 200, csrf)
		request(visitor, "GET", path, nil, 200, "")
		raw = request(visitor, "GET", "/api/contents?kind=writing&preview=1&q=中文检索", nil, 200, "")
		if !strings.Contains(string(raw), `"total":0`) {
			t.Fatalf("隐藏文章仍在公开列表中: %s", raw)
		}
		listPath := "/api/admin/contents?kind=article&status=published&q=中文检索&hidden="
		raw = request(admin, "GET", listPath+"0", nil, 200, csrf)
		if !strings.Contains(string(raw), `"total":0`) {
			t.Fatalf("已发布分类包含隐藏文章: %s", raw)
		}
		raw = request(admin, "GET", listPath+"1", nil, 200, csrf)
		if !strings.Contains(string(raw), `"hidden":true`) {
			t.Fatalf("后台未显示隐藏文章: %s", raw)
		}
		c.Hidden = false
		request(admin, "PUT", adminPath, c, 200, csrf)
		raw = request(admin, "GET", listPath+"1", nil, 200, csrf)
		if !strings.Contains(string(raw), `"total":0`) {
			t.Fatalf("取消隐藏后文章仍在隐藏分类: %s", raw)
		}
		for _, q := range []string{"中文检索", "100%25"} {
			raw = request(visitor, "GET", "/api/contents?q="+q, nil, 200, "")
			if !strings.Contains(string(raw), `"total":1`) {
				t.Fatalf("中文/字面百分号搜索失败: %s", raw)
			}
		}
		c.Status = "draft"
		request(admin, "PUT", fmt.Sprintf("/api/admin/contents/%d", contentID), c, 200, csrf)
		request(visitor, "GET", path, nil, 404, "")
		c.Status = "published"
		request(admin, "PUT", fmt.Sprintf("/api/admin/contents/%d", contentID), c, 200, csrf)
		request(admin, "GET", "/api/admin/contents?status=published&kind=article", nil, 200, csrf)
	})
	t.Run("首页正文预览有长度限制且不暴露草稿", func(t *testing.T) {
		c := model.Content{Kind: "article", Title: "首页正文预览验收", Summary: "不同于正文的手写摘要", Body: "## 正文开头\n\n" + strings.Repeat("中文正文与🌿配图记录。", 300), Status: "draft"}
		var saved struct {
			ID int64 `json:"id"`
		}
		_ = json.Unmarshal(request(admin, "POST", "/api/admin/contents", c, 201, csrf), &saved)
		path := fmt.Sprintf("/api/admin/contents/%d", saved.ID)
		defer request(admin, "DELETE", path, nil, 200, csrf)
		var result struct {
			Items []model.Content `json:"items"`
			Total int             `json:"total"`
		}
		previewPath := "/api/contents?kind=writing&preview=1&q=首页正文预览验收"
		_ = json.Unmarshal(request(visitor, "GET", previewPath, nil, 200, ""), &result)
		if result.Total != 0 {
			t.Fatal("草稿泄漏到正文预览")
		}
		c.Status = "published"
		request(admin, "PUT", path, c, 200, csrf)
		_ = json.Unmarshal(request(visitor, "GET", previewPath, nil, 200, ""), &result)
		if len(result.Items) != 1 || result.Items[0].Body != "" || result.Items[0].BodyPreview != string([]rune(c.Body)[:2000]) {
			t.Fatalf("预览丢失、未截断或包含完整正文: %+v", result)
		}
		for _, listPath := range []string{"/api/contents?kind=writing&q=首页正文预览验收", "/api/admin/contents?preview=1&q=首页正文预览验收"} {
			result.Items = nil
			_ = json.Unmarshal(request(admin, "GET", listPath, nil, 200, csrf), &result)
			if len(result.Items) != 1 || result.Items[0].Body != "" || result.Items[0].BodyPreview != "" {
				t.Fatalf("常规列表返回了正文预览: %s %+v", listPath, result)
			}
		}
		var detail model.Content
		_ = json.Unmarshal(request(visitor, "GET", publicContentPath(saved.ID), nil, 200, ""), &detail)
		if detail.Body != c.Body {
			t.Fatal("完整正文被截断")
		}
	})
	t.Run("日常独立列表、图片顺序、发布和撤回", func(t *testing.T) {
		c := model.Content{Kind: "moment", Body: "日常拆分验收 **配文**", Title: "旧标题", Label: "旧标记", CoverURL: "/old-cover.png", Summary: "旧摘要", Status: "draft"}
		for i := 0; i < 9; i++ {
			c.Images = append(c.Images, fmt.Sprintf("/uploads/moment-%d.png", i))
		}
		var saved struct {
			ID int64 `json:"id"`
		}
		_ = json.Unmarshal(request(admin, "POST", "/api/admin/contents", c, 201, csrf), &saved)
		adminPath := fmt.Sprintf("/api/admin/contents/%d", saved.ID)
		publicPath := publicContentPath(saved.ID)
		defer request(admin, "DELETE", adminPath, nil, 200, csrf)
		request(visitor, "GET", publicPath, nil, 404, "")
		var list struct {
			Items []model.Content `json:"items"`
			Total int             `json:"total"`
		}
		_ = json.Unmarshal(request(visitor, "GET", "/api/contents?kind=moment&q=日常拆分验收", nil, 200, ""), &list)
		if list.Total != 0 {
			t.Fatal("草稿日常泄漏到公开列表")
		}
		c.Status = "published"
		slices.Reverse(c.Images)
		request(admin, "PUT", adminPath, c, 200, csrf)
		var detail model.Content
		_ = json.Unmarshal(request(visitor, "GET", publicPath, nil, 200, ""), &detail)
		if !slices.Equal(detail.Images, c.Images) || detail.Body != c.Body || detail.Title != "" || detail.Label != "" || detail.CoverURL != "" || detail.Summary != "" {
			t.Fatalf("日常字段或图片顺序不正确: %+v", detail)
		}
		for _, prefix := range []string{"/api/contents", "/api/admin/contents"} {
			for _, kind := range []string{"article", "moment"} {
				_ = json.Unmarshal(request(admin, "GET", prefix+"?kind="+kind+"&q=日常拆分验收", nil, 200, csrf), &list)
				want := 0
				if kind == "moment" {
					want = 1
				}
				if list.Total != want {
					t.Fatalf("%s %s 栏目混入了其他形式: %+v", prefix, kind, list)
				}
			}
		}
		c.Images = append(c.Images, "/uploads/tenth.png")
		request(admin, "PUT", adminPath, c, 400, csrf)
		// 超限请求不能覆盖已发布的九张图片。
		_ = json.Unmarshal(request(visitor, "GET", publicPath, nil, 200, ""), &detail)
		if len(detail.Images) != 9 {
			t.Fatal("超限请求改变了已保存的图片")
		}
		c.Images = nil
		request(admin, "PUT", adminPath, c, 200, csrf)
		_ = json.Unmarshal(request(visitor, "GET", publicPath, nil, 200, ""), &detail)
		if len(detail.Images) != 0 || detail.Body != c.Body {
			t.Fatal("纯文字日常保存失败")
		}
		c.Body = ""
		c.Images = []string{"/uploads/only-image.png"}
		request(admin, "PUT", adminPath, c, 200, csrf)
		_ = json.Unmarshal(request(visitor, "GET", publicPath, nil, 200, ""), &detail)
		if detail.Body != "" || !slices.Equal(detail.Images, c.Images) {
			t.Fatal("纯图片日常保存失败")
		}
		c.Images = nil
		request(admin, "PUT", adminPath, c, 400, csrf)
		c.Body = "撤回日常"
		c.Status = "draft"
		request(admin, "PUT", adminPath, c, 200, csrf)
		request(visitor, "GET", publicPath, nil, 404, "")
	})
	t.Run("点赞幂等取消和并发", func(t *testing.T) {
		path := articlePath + "/like"
		request(visitor, "PUT", path, map[string]bool{"liked": true}, 200, "")
		request(visitor, "PUT", path, map[string]bool{"liked": true}, 200, "")
		var count int
		if e := db.QueryRow("SELECT like_count FROM contents WHERE id=?", contentID).Scan(&count); e != nil || count != 1 {
			t.Fatalf("重复点赞实际%d %v", count, e)
		}
		request(visitor, "PUT", path, map[string]bool{"liked": false}, 200, "")
		request(visitor, "PUT", path, map[string]bool{"liked": false}, 200, "")
		var wg sync.WaitGroup
		errs := make(chan error, 12)
		for i := 0; i < 12; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req, _ := http.NewRequest("PUT", server.URL+path, strings.NewReader(`{"liked":true}`))
				req.Header.Set("Content-Type", "application/json")
				resp, e := visitor.Do(req)
				if e != nil {
					errs <- e
					return
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					errs <- fmt.Errorf("HTTP %d", resp.StatusCode)
				}
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Error(err)
		}
		if e := db.QueryRow("SELECT like_count FROM contents WHERE id=?", contentID).Scan(&count); e != nil || count != 1 {
			t.Fatalf("并发点赞计数%d %v", count, e)
		}
	})
	t.Run("浏览30分钟去重及新访客", func(t *testing.T) {
		path := articlePath + "/view"
		request(visitor, "POST", path, nil, 200, "")
		request(visitor, "POST", path, nil, 200, "")
		var count int
		_ = db.QueryRow("SELECT view_count FROM contents WHERE id=?", contentID).Scan(&count)
		if count != 1 {
			t.Fatal("重复访问未去重")
		}
		if _, e := db.Exec("UPDATE content_views SET last_view_at=UTC_TIMESTAMP(6)-INTERVAL 31 MINUTE WHERE content_id=?", contentID); e != nil {
			t.Fatal(e)
		}
		request(visitor, "POST", path, nil, 200, "")
		otherJar, _ := cookiejar.New(nil)
		other := &http.Client{Jar: otherJar}
		request(other, "POST", path, nil, 200, "")
		_ = db.QueryRow("SELECT view_count FROM contents WHERE id=?", contentID).Scan(&count)
		if count != 3 {
			t.Fatalf("去重窗口或新访客计数%d", count)
		}
	})
	t.Run("工作台按访问去重并区分曝光和浏览", func(t *testing.T) {
		request(visitor, "GET", "/api/admin/traffic", nil, 401, "")
		request(admin, "GET", "/api/admin/tasks", nil, 200, csrf)
		v := randomToken()[:32]
		for range 2 {
			request(visitor, "POST", "/api/traffic", map[string]any{"visit": v, "page": "article", "id": contentID}, 200, "")
		}
		likePath := articlePath + "/like"
		request(visitor, "PUT", likePath, map[string]bool{"liked": false}, 200, "")
		request(visitor, "PUT", likePath, map[string]bool{"liked": true}, 200, "")
		request(visitor, "POST", "/api/traffic", map[string]any{"visit": v, "depth": 100, "seconds": 2, "liked": true}, 200, "")
		request(visitor, "POST", "/api/traffic", map[string]any{"visit": v, "depth": 25}, 200, "")
		request(visitor, "POST", "/api/traffic", map[string]any{"visit": randomToken()[:32], "page": "home"}, 200, "")
		var project int64
		if err := db.QueryRow("SELECT id FROM contents WHERE kind='project' AND status='published' LIMIT 1").Scan(&project); err != nil {
			t.Fatal(err)
		}
		key := randomToken()[:32]
		request(visitor, "POST", "/api/traffic", map[string]any{"visit": key, "page": "card", "id": project}, 200, "")
		request(visitor, "POST", "/api/traffic", map[string]any{"visit": key, "github": true, "downloads": 2}, 200, "")
		for _, days := range []string{"1", "7", "90"} {
			raw := request(admin, "GET", "/api/admin/traffic?days="+days, nil, 200, csrf)
			var stats struct {
				PV, UV, Active int
				Ranks          []ranking
				Trend          []point
			}
			if err := json.Unmarshal(raw, &stats); err != nil || stats.PV != 2 || stats.UV != 1 || stats.Active != 1 || len(stats.Ranks) != 2 ||
				stats.Ranks[0].Depth[3] != 1 || stats.Ranks[0].Liked != 1 || stats.Ranks[1].Downloads != 2 || stats.Ranks[1].Github != 1 || stats.Trend[len(stats.Trend)-1].PV != 2 {
				t.Fatal(string(raw))
			}
		}
	})
	var uploaded model.Upload
	uploadFile := func(t *testing.T, name string, data []byte, fields map[string]string, want int) []byte {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		for key, value := range fields {
			_ = writer.WriteField(key, value)
		}
		part, _ := writer.CreateFormFile("file", name)
		_, _ = part.Write(data)
		_ = writer.Close()
		req, _ := http.NewRequest("POST", server.URL+"/api/admin/uploads", &body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("X-CSRF-Token", csrf)
		resp, e := admin.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want {
			t.Fatalf("上传HTTP%d want%d: %s", resp.StatusCode, want, raw)
		}
		return raw
	}
	t.Run("真实图片校验引用保护和删除", func(t *testing.T) {
		uploadFile(t, "fake.jpg", []byte("<script>alert(1)</script>"), nil, 400)
		uploadFile(t, "vector.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), nil, 400)
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		img.Set(1, 1, color.RGBA{255, 80, 40, 255})
		var pngData bytes.Buffer
		_ = png.Encode(&pngData, img)
		raw := uploadFile(t, "验收配图.png", append(pngData.Bytes(), []byte("UNWANTED-METADATA")...), nil, 201)
		if e := json.Unmarshal(raw, &uploaded); e != nil {
			t.Fatal(e)
		}
		saved, e := os.ReadFile(filepath.Join(app.cfg.UploadDir, uploaded.Filename))
		if e != nil || len(saved) < 12 || string(saved[:4]) != "RIFF" ||
			string(saved[8:12]) != "WEBP" || bytes.Contains(saved, []byte("UNWANTED-METADATA")) {
			t.Fatal("上传目录应保存重新编码后的 WebP")
		}
		if !strings.HasSuffix(uploaded.URL, ".webp") || uploaded.MIME != "image/webp" ||
			uploaded.Size != int64(len(saved)) || uploaded.Width != 4 || uploaded.Height != 4 {
			t.Fatalf("上传结果应记录 WebP 成品的属性: %+v", uploaded)
		}
		files, err := os.ReadDir(app.cfg.UploadDir)
		if err != nil || len(files) != 1 || files[0].Name() != uploaded.Filename {
			t.Fatalf("上传目录应仅包含压缩成品: %v, %v", files, err)
		}
		if got := request(visitor, "GET", uploaded.URL, nil, 200, ""); !bytes.Equal(got, saved) {
			t.Fatal("图片访问接口应返回 WebP 成品")
		}
		assertUnused := func(want bool) {
			t.Helper()
			report := request(admin, "GET", "/api/admin/uploads?kind=unused", nil, 200, csrf)
			if strings.Contains(string(report), uploaded.Filename) != want {
				t.Fatalf("未引用图片筛选有误: %s", report)
			}
		}
		assertUnused(true)
		request(admin, "PUT", "/api/admin/timeline", timelinePage{Entries: []timelineEntry{{Period: "2024", Title: "测试", First: uploaded.URL}}}, 200, csrf)
		assertUnused(false)
		for query, want := range map[string]bool{"kind=timeline": true, "content_id=0": false, "": true} {
			got := request(admin, "GET", "/api/admin/uploads?"+query, nil, 200, csrf)
			if strings.Contains(string(got), uploaded.Filename) != want || (want && !strings.Contains(string(got), "\"timeline\":true")) {
				t.Fatalf("时间线分类 %s: %s", query, got)
			}
		}
		request(admin, "PUT", "/api/admin/timeline", timelinePage{Entries: []timelineEntry{}}, 200, csrf)
		assertUnused(true)
		c := model.Content{Kind: "moment", Body: "短动态中文记录", Images: []string{uploaded.URL}, TechStack: []string{}, Status: "published"}
		raw = request(admin, "POST", "/api/admin/contents", c, 201, csrf)
		assertUnused(false)
		var created map[string]int64
		_ = json.Unmarshal(raw, &created)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", uploaded.ID), nil, 409, csrf)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", created["id"]), nil, 200, csrf)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", uploaded.ID), nil, 200, csrf)
		request(visitor, "GET", uploaded.URL, nil, 404, "")

		uploadFile(t, "fake.webp", []byte("RIFFxxxxWEBP"), nil, 400)
		var roundTrip model.Upload
		if err := json.Unmarshal(uploadFile(t, "封面.webp", saved, nil, 201), &roundTrip); err != nil || roundTrip.Width != 4 || roundTrip.Height != 4 || roundTrip.MIME != "image/webp" {
			t.Fatalf("WebP 重传失败: %+v %v", roundTrip, err)
		}
		request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", roundTrip.ID), nil, 200, csrf)
		legacyName := randomToken() + ".png"
		if err := os.WriteFile(filepath.Join(app.cfg.UploadDir, legacyName), pngData.Bytes(), 0640); err != nil {
			t.Fatal(err)
		}
		result, err := db.Exec("INSERT INTO uploads(filename,original_name,mime_type,size_bytes,width,height) VALUES(?,?,?,?,?,?)",
			legacyName, "旧图片.png", "image/png", pngData.Len(), 4, 4)
		if err != nil {
			t.Fatal(err)
		}
		if got := request(visitor, "GET", "/uploads/"+legacyName, nil, 200, ""); !bytes.Equal(got, pngData.Bytes()) {
			t.Fatal("旧图片地址应仍可读取")
		}
		legacyID, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", legacyID), nil, 200, csrf)
	})
	t.Run("手动压缩减少体积并更新胶卷引用", func(t *testing.T) {
		img := image.NewNRGBA(image.Rect(0, 0, 160, 120))
		for y := 0; y < 120; y++ {
			for x := 0; x < 160; x++ {
				img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * y), G: uint8(x*x + y), B: uint8(y*y + x), A: 255})
			}
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		var u model.Upload
		if err := json.Unmarshal(uploadFile(t, "压缩.png", buf.Bytes(), nil, 201), &u); err != nil {
			t.Fatal(err)
		}
		request(admin, "PUT", "/api/admin/timeline", timelinePage{Entries: []timelineEntry{{Period: "2024", Title: "测试", First: u.URL}}}, 200, csrf)
		path := fmt.Sprintf("/api/admin/uploads/%d/compress", u.ID)
		request(visitor, "PUT", path, nil, 401, "")
		var got model.Upload
		if err := json.Unmarshal(request(admin, "PUT", path, nil, 200, csrf), &got); err != nil || got.Size >= u.Size || got.Width != 160 || got.Height != 120 || got.Revision != 1 || !got.Timeline {
			t.Fatalf("压缩结果异常 %+v %v", got, err)
		}
		if !bytes.Contains(request(visitor, "GET", "/api/timeline", nil, 200, ""), []byte(got.URL)) {
			t.Fatal("未更新引用")
		}
		if _, err := webp.Decode(bytes.NewReader(request(visitor, "GET", got.URL, nil, 200, ""))); err != nil {
			t.Fatal(err)
		}
		request(admin, "PUT", "/api/admin/timeline", timelinePage{Entries: []timelineEntry{}}, 200, csrf)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", u.ID), nil, 200, csrf)
	})
	t.Run("图片旋转持久保存尺寸和像素并更新全部引用及分类摘要", func(t *testing.T) {
		img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
		img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
		img.SetNRGBA(2, 1, color.NRGBA{B: 255, A: 128})
		var pngData bytes.Buffer
		_ = png.Encode(&pngData, img)
		var u model.Upload
		_ = json.Unmarshal(uploadFile(t, "旋转.png", pngData.Bytes(), nil, 201), &u)
		originalURL := u.URL
		originalImage, err := webp.Decode(bytes.NewReader(request(visitor, "GET", u.URL, nil, 200, "")))
		if err != nil {
			t.Fatal(err)
		}
		originalSettings, err := app.settings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		settings := originalSettings
		settings.AvatarURL = server.URL + u.URL
		request(admin, "PUT", "/api/admin/settings", settings, 200, csrf)
		var created struct {
			ID int64 `json:"id"`
		}
		c := model.Content{Kind: "moment", Body: "旋转示例 **正文**\n![配图](" + u.URL + ")", Images: []string{u.URL}, Status: "published"}
		_ = json.Unmarshal(request(admin, "POST", "/api/admin/contents", c, 201, csrf), &created)
		id := created.ID
		c = model.Content{Kind: "article", Title: "旋转引用", Body: "![图](" + server.URL + u.URL + ")", CoverURL: u.URL, Status: "draft"}
		_ = json.Unmarshal(request(admin, "POST", "/api/admin/contents", c, 201, csrf), &created)
		articleID := created.ID
		groups := request(admin, "GET", "/api/admin/uploads/groups", nil, 200, csrf)
		if !bytes.Contains(groups, []byte(`"body_preview":"旋转示例`)) || !bytes.Contains(groups, []byte(`"image_count":1`)) {
			t.Fatal("分类没有返回日常摘要和图片数量")
		}
		path := fmt.Sprintf("/api/admin/uploads/%d/rotate", u.ID)
		request(visitor, "PUT", path, map[string]string{"direction": "right"}, 401, "")
		request(admin, "PUT", path, map[string]string{"direction": "right"}, 403, "")
		request(admin, "PUT", path, map[string]string{"direction": "invalid"}, 400, csrf)
		request(admin, "PUT", "/api/admin/uploads/9999999/rotate", map[string]string{"direction": "right"}, 404, csrf)
		// 引用更新失败时，图片文件和已写入事务的 revision 都必须保持原状。
		if _, err := db.Exec("CREATE TRIGGER reject_rotation BEFORE UPDATE ON contents FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='rotation fixture failure'"); err != nil {
			t.Fatal(err)
		}
		beforeFailure := request(visitor, "GET", originalURL, nil, 200, "")
		request(admin, "PUT", path, map[string]string{"direction": "right"}, 500, csrf)
		if _, err := db.Exec("DROP TRIGGER reject_rotation"); err != nil {
			t.Fatal(err)
		}
		var revision int64
		if err := db.QueryRow("SELECT revision FROM uploads WHERE id=?", u.ID).Scan(&revision); err != nil || revision != 0 {
			t.Fatal("失败的旋转改变了图片版本")
		}
		if !bytes.Equal(beforeFailure, request(visitor, "GET", originalURL, nil, 200, "")) {
			t.Fatal("失败的旋转改变了原图文件")
		}
		for turn := 1; turn <= 4; turn++ {
			if err := json.Unmarshal(request(admin, "PUT", path, map[string]string{"direction": "right"}, 200, csrf), &u); err != nil {
				t.Fatal(err)
			}
			if u.Revision != int64(turn) || u.URL != fmt.Sprintf("%s?v=%d", originalURL, turn) {
				t.Fatalf("图片版本没有更新: %+v", u)
			}
			decoded, err := webp.Decode(bytes.NewReader(request(visitor, "GET", u.URL, nil, 200, "")))
			if err != nil {
				t.Fatal(err)
			}
			wantSize := image.Pt(3, 2)
			if turn%2 == 1 {
				wantSize = image.Pt(2, 3)
			}
			if decoded.Bounds().Size() != wantSize || image.Pt(u.Width, u.Height) != wantSize {
				t.Fatal("旋转后的尺寸错误")
			}
			if turn == 1 && color.NRGBAModel.Convert(decoded.At(1, 0)) != color.NRGBAModel.Convert(originalImage.At(0, 0)) {
				t.Fatalf("向右旋转的像素位置错误: got=%v want=%v", color.NRGBAModel.Convert(decoded.At(1, 0)), color.NRGBAModel.Convert(originalImage.At(0, 0)))
			}
			if turn == 4 {
				for y := 0; y < 2; y++ {
					for x := 0; x < 3; x++ {
						if color.NRGBAModel.Convert(decoded.At(x, y)) != color.NRGBAModel.Convert(originalImage.At(x, y)) {
							t.Fatal("四次旋转后像素或透明度发生变化")
						}
					}
				}
			}
			var moment, article model.Content
			_ = json.Unmarshal(request(admin, "GET", fmt.Sprintf("/api/admin/contents/%d", id), nil, 200, csrf), &moment)
			_ = json.Unmarshal(request(admin, "GET", fmt.Sprintf("/api/admin/contents/%d", articleID), nil, 200, csrf), &article)
			if len(moment.Images) != 1 || moment.Images[0] != u.URL || !strings.Contains(moment.Body, u.URL) || article.CoverURL != u.URL || !strings.Contains(article.Body, server.URL+u.URL) {
				t.Fatal("内容引用没有更新为旋转后的版本")
			}
			currentSettings, _ := app.settings(context.Background())
			if currentSettings.AvatarURL != server.URL+u.URL {
				t.Fatal("头像引用没有更新")
			}
			var listed struct {
				Items []model.Upload `json:"items"`
			}
			_ = json.Unmarshal(request(admin, "GET", "/api/admin/uploads", nil, 200, csrf), &listed)
			if len(listed.Items) != 1 || listed.Items[0].URL != u.URL {
				t.Fatal("刷新图片库后丢失了旋转版本")
			}
		}
		request(visitor, "GET", originalURL, nil, 200, "")
		request(admin, "PUT", path, map[string]string{"direction": "left"}, 200, csrf)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", id), nil, 200, csrf)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", articleID), nil, 200, csrf)
		request(admin, "PUT", "/api/admin/settings", originalSettings, 200, csrf)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", u.ID), nil, 200, csrf)
		files, _ := os.ReadDir(app.cfg.UploadDir)
		if len(files) != 0 {
			t.Fatalf("旋转留下了未清理的图片文件: %v", files)
		}
	})
	t.Run("图片分类识别旧引用、首次保存归档、移动和重试", func(t *testing.T) {
		var pngData bytes.Buffer
		if err := png.Encode(&pngData, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
			t.Fatal(err)
		}
		imageUpload := func(name string, fields map[string]string, want int) model.Upload {
			t.Helper()
			var image model.Upload
			if err := json.Unmarshal(uploadFile(t, name, pngData.Bytes(), fields, want), &image); err != nil {
				t.Fatal(err)
			}
			return image
		}
		createArticle := func(input map[string]any) int64 {
			t.Helper()
			input["kind"], input["status"] = "article", "draft"
			var created map[string]int64
			if err := json.Unmarshal(request(admin, "POST", "/api/admin/contents", input, 201, csrf), &created); err != nil {
				t.Fatal(err)
			}
			return created["id"]
		}
		assertUploads := func(query string, want ...int64) {
			t.Helper()
			var page struct {
				Items []model.Upload `json:"items"`
				Total int            `json:"total"`
			}
			if err := json.Unmarshal(request(admin, "GET", "/api/admin/uploads?"+query, nil, 200, ""), &page); err != nil {
				t.Fatal(err)
			}
			ids := []int64{}
			for _, image := range page.Items {
				ids = append(ids, image.ID)
			}
			if !slices.Equal(ids, want) || page.Total != len(want) {
				t.Fatalf("图片查询 %s 返回 %v，期望 %v", query, ids, want)
			}
		}
		legacy := imageUpload("旧图100%.png", nil, 201)
		pending := imageUpload("批量预备图.png", nil, 201)
		first := createArticle(map[string]any{
			"title": "图片分组文章", "body": "![旧图](" + legacy.URL + ")", "upload_ids": []int64{pending.ID},
		})
		second := createArticle(map[string]any{
			"title": "复用旧图的文章", "cover_url": server.URL + legacy.URL, "upload_ids": []int64{pending.ID},
		})
		firstQuery := fmt.Sprintf("content_id=%d", first)
		secondQuery := fmt.Sprintf("content_id=%d", second)
		assertUploads(firstQuery, pending.ID, legacy.ID)
		assertUploads(secondQuery, legacy.ID)
		assertUploads("kind=article", pending.ID, legacy.ID)
		assertUploads("kind=project")
		assertUploads("content_id=0")
		assertUploads(firstQuery+"&q=100%25", legacy.ID)
		assertUploads(firstQuery + "&q=%5F")
		if groups := request(admin, "GET", "/api/admin/uploads/groups", nil, 200, ""); !bytes.Contains(groups, []byte("图片分组文章")) {
			t.Fatalf("分类未包含新文章：%s", groups)
		}
		fields := map[string]string{"content_id": fmt.Sprint(first), "upload_key": randomToken()[:32]}
		fresh := imageUpload("新图.png", fields, 201)
		retry := imageUpload("新图.png", fields, 200)
		if retry.ID != fresh.ID || retry.URL != fresh.URL {
			t.Fatalf("重试重复创建了图片：%+v %+v", fresh, retry)
		}
		assertUploads(firstQuery, fresh.ID, pending.ID, legacy.ID)
		groupPath := fmt.Sprintf("/api/admin/uploads/%d/group", fresh.ID)
		request(admin, "PUT", groupPath, map[string]int64{"content_id": 99999999}, 404, csrf)
		request(admin, "PUT", groupPath, map[string]int64{"content_id": second}, 200, csrf)
		request(admin, "PUT", groupPath, map[string]int64{"content_id": second}, 200, csrf)
		assertUploads(secondQuery, fresh.ID, legacy.ID)
		request(visitor, "GET", fresh.URL, nil, 200, "")
		request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", second), nil, 200, csrf)
		assertUploads("content_id=0", fresh.ID)
		for _, id := range []int64{fresh.ID, pending.ID} {
			request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", id), nil, 200, csrf)
		}
		request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", legacy.ID), nil, 409, csrf)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", first), nil, 200, csrf)
		request(admin, "DELETE", fmt.Sprintf("/api/admin/uploads/%d", legacy.ID), nil, 200, csrf)
	})
	t.Run("GitHub选择导入同步保留自定义字段", func(t *testing.T) {
		assertRepoContent := func(wantID int64) {
			t.Helper()
			var list struct {
				Items []github.Repository `json:"items"`
			}
			if e := json.Unmarshal(request(admin, "GET", "/api/admin/github/repos", nil, 200, csrf), &list); e != nil {
				t.Fatal(e)
			}
			if len(list.Items) != 1 || list.Items[0].ContentID != wantID || list.Items[0].Selected != (wantID != 0) {
				t.Fatalf("仓库关联的作品编号异常，期望 %d: %+v", wantID, list.Items)
			}
		}
		assertRepoContent(0)
		body := map[string]any{"ids": []int64{999001}}
		request(admin, "POST", "/api/admin/github/import", body, 200, csrf)
		raw := request(admin, "POST", "/api/admin/github/import", body, 200, csrf)
		if !strings.Contains(string(raw), `"imported":0`) {
			t.Fatal("重复导入产生了新项目")
		}
		var id int64
		var status string
		_ = db.QueryRow("SELECT id,status FROM contents JOIN project_github ON id=content_id WHERE repo_id=999001").Scan(&id, &status)
		if status != "draft" {
			t.Fatal("导入自动发布")
		}
		assertRepoContent(id)
		// 仓库改名后仍按 GitHub 编号关联；没有编号的旧作品按名称匹配。
		if _, e := db.Exec("UPDATE project_github SET repo_full_name='fixture/previous-name' WHERE content_id=?", id); e != nil {
			t.Fatal(e)
		}
		assertRepoContent(id)
		if _, e := db.Exec("UPDATE project_github SET repo_id=NULL,repo_full_name='FIXTURE/FIXTURE-REPO' WHERE content_id=?", id); e != nil {
			t.Fatal(e)
		}
		assertRepoContent(id)
		if _, e := db.Exec("UPDATE project_github SET repo_id=999001,repo_full_name='fixture/fixture-repo' WHERE content_id=?", id); e != nil {
			t.Fatal(e)
		}
		if _, e := db.Exec("UPDATE contents SET title='手写项目名',summary='手写摘要',body='手写正文',sort_order=7,featured=1 WHERE id=?", id); e != nil {
			t.Fatal(e)
		}
		path := fmt.Sprintf("/api/admin/contents/%d", id)
		var edited model.Content
		if e := json.Unmarshal(request(admin, "GET", path, nil, 200, csrf), &edited); e != nil {
			t.Fatal(e)
		}
		name, description, url, date, hidden := "自定义仓库卡片名", "可搜索的卡片简介", "https://example.com/repo", "2026-09-01T00:00:00+08:00", ""
		edited.RepoOverrides = model.RepoOverrides{Name: &name, Description: &description, Language: &hidden, URL: &url, UpdatedAt: &date}
		edited.ReleaseURL = "https://example.com/download"
		request(admin, "PUT", path, edited, 200, csrf)
		raw = request(admin, "POST", "/api/admin/github/sync", nil, 200, csrf)
		var result syncResult
		_ = json.Unmarshal(raw, &result)
		if result.Updated != 1 || len(result.Errors) != 4 {
			t.Fatalf("同步结果异常: %s", raw)
		}
		c, e := repository.ScanContent(db.QueryRow("SELECT "+repository.ContentColumns+repository.ContentFrom+"WHERE id=?", id))
		if e != nil {
			t.Fatal(e)
		}
		if c.Title != "手写项目名" || c.Summary != "手写摘要" || c.Body != "手写正文" || c.Status != "draft" || !c.Featured || c.SortOrder != 7 || c.RepoDescription != "来自同步的仓库描述" {
			t.Fatalf("同步覆盖了展示字段: %+v", c)
		}
		overrides := c.RepoOverrides
		if overrides.Name == nil || *overrides.Name != name || overrides.Description == nil || *overrides.Description != description || overrides.Language == nil || *overrides.Language != "" || overrides.URL == nil || *overrides.URL != url || overrides.UpdatedAt == nil || *overrides.UpdatedAt != date || c.ReleaseURL != edited.ReleaseURL {
			t.Fatalf("同步覆盖了仓库卡片自定义字段: %+v", overrides)
		}
		for _, group := range []struct {
			kind    string
			project bool
		}{{"project", true}, {"writing", false}, {"article", false}, {"moment", false}} {
			var list struct {
				Items []model.Content `json:"items"`
			}
			_ = json.Unmarshal(request(admin, "GET", "/api/admin/contents?kind="+group.kind, nil, 200, csrf), &list)
			for _, item := range list.Items {
				if (item.Kind == "project") != group.project {
					t.Fatalf("管理分组混入了其他内容: %s %+v", group.kind, item)
				}
			}
		}
		var search struct {
			Total int `json:"total"`
		}
		_ = json.Unmarshal(request(admin, "GET", "/api/admin/contents?kind=project&q=可搜索的卡片简介", nil, 200, csrf), &search)
		if search.Total != 1 {
			t.Fatal("自定义仓库信息无法搜索")
		}
		// 旧客户端不传自定义字段时保留已有配置；传空对象时恢复 GitHub。
		encoded, _ := json.Marshal(edited)
		var oldClient map[string]any
		_ = json.Unmarshal(encoded, &oldClient)
		delete(oldClient, "repo_overrides")
		request(admin, "PUT", path, oldClient, 200, csrf)
		_ = json.Unmarshal(request(admin, "GET", path, nil, 200, csrf), &c)
		if c.RepoOverrides.Name == nil || *c.RepoOverrides.Name != name {
			t.Fatal("未提供自定义字段时丢失了配置")
		}
		edited.RepoOverrides = model.RepoOverrides{}
		request(admin, "PUT", path, edited, 200, csrf)
		var reset model.Content
		_ = json.Unmarshal(request(admin, "GET", path, nil, 200, csrf), &reset)
		if reset.RepoOverrides.Name != nil || reset.RepoOverrides.Language != nil || reset.RepoName != "fixture-repo" {
			t.Fatal("无法恢复 GitHub 信息")
		}
		oldClient["repo_source"] = "https://github.com/fixture/other.git"
		oldClient["repo_sync_paused"] = true
		request(admin, "PUT", path, oldClient, 200, csrf)
		var switched model.Content
		_ = json.Unmarshal(request(admin, "GET", path, nil, 200, csrf), &switched)
		if !switched.RepoSyncPaused || switched.RepoFullName != "fixture/other" || switched.RepoName != "other" || switched.Title != edited.Title {
			t.Fatalf("更改来源失败: %+v", switched)
		}
		if res, err := app.syncRepos(context.Background(), "scheduled"); err != nil || res.Updated != 0 {
			t.Fatal("暂停后仍然同步", res, err)
		}
		oldClient["repo_source"] = "invalid"
		request(admin, "PUT", path, oldClient, 400, csrf)
		delete(oldClient, "repo_source")
		oldClient["repo_sync_paused"] = false
		request(admin, "PUT", path, oldClient, 200, csrf)
		if res, err := app.syncRepos(context.Background(), "manual"); err != nil || res.Updated != 1 {
			t.Fatal("恢复同步失败", res, err)
		}
		oldClient["repo_source"] = ""
		request(admin, "PUT", path, oldClient, 200, csrf)
		var cleared model.Content
		_ = json.Unmarshal(request(admin, "GET", path, nil, 200, csrf), &cleared)
		if cleared.RepoFullName != "" || cleared.RepoID != nil || cleared.RepoURL != "" {
			t.Fatal("解除关联失败")
		}
		oldClient["repo_source"] = "fixture/fixture-repo"
		request(admin, "PUT", path, oldClient, 200, csrf)
		request(visitor, "GET", fmt.Sprintf("/api/contents/%d", id), nil, 404, "")
	})
	t.Run("手动作品仓库卡片及输入校验", func(t *testing.T) {
		stringPointer := func(s string) *string { return &s }
		name, description, url, date := "独立作品的仓库", "独立作品简介", "https://example.com/source", "2026-11-02T00:00:00+08:00"
		c := model.Content{Kind: "project", Title: "手动作品", Status: "published", RepoOverrides: model.RepoOverrides{Name: &name, Description: &description, URL: &url, UpdatedAt: &date}}
		raw := request(admin, "POST", "/api/admin/contents", c, 201, csrf)
		var saved struct {
			ID int64 `json:"id"`
		}
		_ = json.Unmarshal(raw, &saved)
		path := fmt.Sprintf("/api/admin/contents/%d", saved.ID)
		var public model.Content
		_ = json.Unmarshal(request(visitor, "GET", publicContentPath(saved.ID), nil, 200, ""), &public)
		if public.RepoOverrides.Name == nil || *public.RepoOverrides.Name != name || public.RepoFullName != "" {
			t.Fatalf("手动卡片未保存或伪造同步来源: %+v", public)
		}
		for _, invalid := range []model.RepoOverrides{
			{URL: stringPointer("javascript:alert(1)")},
			{UpdatedAt: stringPointer("2026-02-30T00:00:00Z")},
			{Name: stringPointer(strings.Repeat("字", 256))},
		} {
			c.RepoOverrides = invalid
			request(admin, "PUT", path, c, 400, csrf)
			request(admin, "POST", "/api/admin/contents", c, 400, csrf)
		}
		request(admin, "DELETE", path, nil, 200, csrf)
	})
	t.Run("每日任务去重及停机补执行", func(t *testing.T) {
		app.cfg.SyncHour = 0
		ran, err := app.runScheduled(context.Background(), time.Now())
		if err != nil || ran {
			t.Fatalf("同日不应重复执行: %v %v", ran, err)
		}
		previous := syncResult{At: time.Now().Add(-24 * time.Hour)}
		raw, _ := json.Marshal(previous)
		if _, err = db.Exec("UPDATE app_state SET state_value=? WHERE state_key='github_sync'", raw); err != nil {
			t.Fatal(err)
		}
		ran, err = app.runScheduled(context.Background(), time.Now())
		if err != nil || !ran {
			t.Fatalf("未补执行到期任务: %v %v", ran, err)
		}
		var saved string
		if err = db.QueryRow("SELECT state_value FROM app_state WHERE state_key='github_sync'").Scan(&saved); err != nil {
			t.Fatal(err)
		}
		var result syncResult
		_ = json.Unmarshal([]byte(saved), &result)
		if result.Trigger != "daily" || result.Updated != 1 {
			t.Fatalf("每日任务结果不正确: %s", saved)
		}
		ran, err = app.runScheduled(context.Background(), time.Now())
		if err != nil || ran {
			t.Fatalf("当天任务发生重复: %v %v", ran, err)
		}
	})
	t.Run("多项标记与主要语言保存及公开展示", func(t *testing.T) {
		labels := strings.Repeat("甲", 30) + "\n" + strings.Repeat("乙", 30)
		languages := strings.Repeat("A", 60) + "\n" + strings.Repeat("B", 60)
		for _, kind := range []string{"article", "project"} {
			c := model.Content{Kind: kind, Title: "多项标记验收", Status: "published", Label: " \r\n" + strings.ReplaceAll(labels, "\n", "\r\n") + "\n" + strings.Repeat("甲", 30)}
			if kind == "project" {
				c.RepoOverrides.Language = &languages
			}
			var saved struct {
				ID int64 `json:"id"`
			}
			if e := json.Unmarshal(request(admin, "POST", "/api/admin/contents", c, 201, csrf), &saved); e != nil {
				t.Fatal(e)
			}
			var fetched model.Content
			if e := json.Unmarshal(request(visitor, "GET", publicContentPath(saved.ID), nil, 200, ""), &fetched); e != nil {
				t.Fatal(e)
			}
			if fetched.Label != labels {
				t.Fatalf("标记未按换行规范化保存: %q", fetched.Label)
			}
			if kind == "project" && (fetched.RepoOverrides.Language == nil || *fetched.RepoOverrides.Language != languages) {
				t.Fatal("多项主要语言未完整保存")
			}
			request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", saved.ID), nil, 200, csrf)
		}
	})
	t.Run("作品拖动排序与公开顺序一致且只修改顺序", func(t *testing.T) {
		ids := []int64{}
		for i, kind := range []string{"project", "project", "project", "project", "article"} {
			c := model.Content{Kind: kind, Title: fmt.Sprintf("拖动排序验收 %d", i), Summary: "原有摘要", Body: "完整正文", Status: "published", Featured: i%2 == 0, SortOrder: 100}
			if i == 1 {
				c.Status = "draft"
			}
			var saved struct {
				ID int64 `json:"id"`
			}
			if err := json.Unmarshal(request(admin, "POST", "/api/admin/contents", c, 201, csrf), &saved); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, saved.ID)
			defer request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", saved.ID), nil, 200, csrf)
		}
		list := func(path string) []model.Content {
			t.Helper()
			var result struct {
				Items []model.Content `json:"items"`
			}
			if err := json.Unmarshal(request(admin, "GET", path, nil, 200, csrf), &result); err != nil {
				t.Fatal(err)
			}
			return result.Items
		}
		listIDs := func(items []model.Content) []int64 {
			result := []int64{}
			for _, item := range items {
				result = append(result, item.ID)
			}
			return result
		}
		path := "/api/admin/contents?kind=project&limit=100"
		original := list(path)
		expected := listIDs(original)
		// 调整不相邻的两件作品，兼容精选、搜索和分页后的部分列表。
		selected := []int64{expected[len(expected)-1], expected[0]}
		expected[0], expected[len(expected)-1] = selected[0], selected[1]
		before := map[int64]model.Content{}
		for _, item := range original {
			if err := json.Unmarshal(request(admin, "GET", fmt.Sprintf("/api/admin/contents/%d", item.ID), nil, 200, csrf), &item); err != nil {
				t.Fatal(err)
			}
			before[item.ID] = item
		}
		var saved struct {
			Items []projectPosition `json:"items"`
		}
		if err := json.Unmarshal(request(admin, "PUT", "/api/admin/projects/order", map[string]any{"ids": selected}, 200, csrf), &saved); err != nil {
			t.Fatal(err)
		}
		if len(saved.Items) != 2 || saved.Items[0].ID != selected[0] || saved.Items[0].SortOrder != 0 || saved.Items[1].ID != selected[1] || saved.Items[1].SortOrder != len(expected)-1 {
			t.Fatalf("排序响应无效: %+v", saved.Items)
		}
		after := list(path)
		if !slices.Equal(listIDs(after), expected) {
			t.Fatalf("后台顺序无效: %v，期望 %v", listIDs(after), expected)
		}
		for i, item := range after {
			if item.SortOrder != i {
				t.Fatalf("排序未规范化: %+v", item)
			}
			var full model.Content
			if err := json.Unmarshal(request(admin, "GET", fmt.Sprintf("/api/admin/contents/%d", item.ID), nil, 200, csrf), &full); err != nil {
				t.Fatal(err)
			}
			full.SortOrder = before[item.ID].SortOrder
			oldJSON, _ := json.Marshal(before[item.ID])
			newJSON, _ := json.Marshal(full)
			if !bytes.Equal(oldJSON, newJSON) {
				t.Fatalf("排序修改了作品其他字段: %s -> %s", oldJSON, newJSON)
			}
		}
		for _, featured := range []bool{false, true} {
			publicPath := "/api/contents?kind=project&limit=100"
			want := []int64{}
			if featured {
				publicPath += "&featured=1"
			}
			for _, item := range after {
				if item.Status == "published" && (!featured || item.Featured) {
					want = append(want, item.ID)
				}
			}
			if got := listIDs(list(publicPath)); !slices.Equal(got, want) {
				t.Fatalf("公开顺序与后台不一致: %v，期望 %v", got, want)
			}
		}
		for _, invalid := range []struct {
			ids  []int64
			code int
		}{
			{nil, 400}, {[]int64{ids[0]}, 400}, {[]int64{ids[0], ids[0]}, 400},
			{[]int64{ids[0], -1}, 400}, {make([]int64, 101), 400},
			{[]int64{ids[0], ids[4]}, 404}, {[]int64{ids[0], 999999999}, 404},
		} {
			request(admin, "PUT", "/api/admin/projects/order", map[string]any{"ids": invalid.ids}, invalid.code, csrf)
			if !slices.Equal(listIDs(list(path)), expected) {
				t.Fatal("无效请求改变了作品顺序")
			}
		}
		// 再次提交相同顺序保持幂等。
		request(admin, "PUT", "/api/admin/projects/order", map[string]any{"ids": selected}, 200, csrf)
		if !slices.Equal(listIDs(list(path)), expected) {
			t.Fatal("重复提交改变了顺序")
		}
	})
	t.Run("版权和备案设置兼容旧数据并支持修改清空与链接校验", func(t *testing.T) {
		original, err := app.settings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			raw, _ := json.Marshal(original)
			if _, err := db.Exec("UPDATE settings SET payload=? WHERE id=1", raw); err != nil {
				t.Error(err)
			}
		}()
		// 缺少页脚字段时保持空白，不再填入硬编码的版权或备案信息。
		if _, err := db.Exec("UPDATE settings SET payload=JSON_REMOVE(payload,'$.copyright_text','$.icp_number','$.icp_url','$.police_number','$.police_url') WHERE id=1"); err != nil {
			t.Fatal(err)
		}
		readSettings := func(path string) model.SiteSettings {
			t.Helper()
			raw := request(admin, "GET", path, nil, 200, csrf)
			var settings model.SiteSettings
			if path == "/api/site" {
				var result struct {
					Settings model.SiteSettings `json:"settings"`
				}
				if err := json.Unmarshal(raw, &result); err != nil {
					t.Fatal(err)
				}
				return result.Settings
			}
			if err := json.Unmarshal(raw, &settings); err != nil {
				t.Fatal(err)
			}
			return settings
		}
		s := readSettings("/api/admin/settings")
		if s.CopyrightText != "" || s.ICPNumber != "" || s.ICPURL != "" || s.PoliceNumber != "" || s.PoliceURL != "" || s.Name != original.Name || s.Intro != original.Intro {
			t.Fatalf("缺失的页脚字段未保持空白或改变了已有文案: %+v", s)
		}
		s.CopyrightText = "  example.com  "
		s.ICPNumber = " 测ICP备123456号-2 "
		s.ICPURL = " https://beian.miit.gov.cn/ "
		s.PoliceNumber = " 测公网安备 12345678901234号 "
		s.PoliceURL = " https://beian.mps.gov.cn/#/query/webSearch?code=12345678901234 "
		request(admin, "PUT", "/api/admin/settings", s, 200, csrf)
		s = readSettings("/api/site")
		if !s.ICPVisible || !s.PoliceVisible {
			t.Fatal("旧设置应默认显示已有备案信息")
		}
		// 隐藏和恢复均保留用户填写的编号与链接。
		for _, visible := range []bool{false, true, false} {
			s.ICPVisible, s.PoliceVisible = visible, visible
			request(admin, "PUT", "/api/admin/settings", s, 200, csrf)
			got := readSettings("/api/site")
			if got.ICPVisible != visible || got.PoliceVisible != visible || got.ICPNumber != s.ICPNumber || got.PoliceNumber != s.PoliceNumber || got.ICPURL != s.ICPURL || got.PoliceURL != s.PoliceURL {
				t.Fatal("切换显示时丢失了备案信息")
			}
		}
		if s.CopyrightText != "example.com" || s.ICPNumber != "测ICP备123456号-2" || s.PoliceNumber != "测公网安备 12345678901234号" || s.ICPURL != strings.TrimSpace(s.ICPURL) || s.PoliceURL != strings.TrimSpace(s.PoliceURL) {
			t.Fatalf("页脚设置未公开或未规范化: %+v", s)
		}
		fields := []string{"copyright_text", "icp_number", "icp_url", "police_number", "police_url", "icp_visible", "police_visible"}
		raw, _ := json.Marshal(s)
		var oldClient map[string]any
		_ = json.Unmarshal(raw, &oldClient)
		for _, field := range fields {
			delete(oldClient, field)
		}
		request(admin, "PUT", "/api/admin/settings", oldClient, 200, csrf)
		checkUnchanged := func() {
			t.Helper()
			got := readSettings("/api/site")
			wantJSON, _ := json.Marshal(s)
			gotJSON, _ := json.Marshal(got)
			if !bytes.Equal(wantJSON, gotJSON) {
				t.Fatalf("旧客户端或无效请求改变了设置: %s -> %s", wantJSON, gotJSON)
			}
		}
		checkUnchanged()
		for _, invalid := range []struct{ field, value string }{
			{"copyright_text", strings.Repeat("字", 201)},
			{"icp_number", strings.Repeat("字", 201)},
			{"police_number", strings.Repeat("字", 201)},
			{"icp_url", "javascript:alert(1)"},
			{"police_url", "data:text/html,test"},
			{"icp_url", "//example.com"},
			{"police_url", "https://user:password@example.com/"},
			{"police_url", "https://example.com/" + strings.Repeat("x", 1000)},
		} {
			var input map[string]any
			_ = json.Unmarshal(raw, &input)
			input[invalid.field] = invalid.value
			request(admin, "PUT", "/api/admin/settings", input, 400, csrf)
			checkUnchanged()
		}
		s.CopyrightText, s.ICPNumber, s.ICPURL, s.PoliceNumber, s.PoliceURL = "", "", "", "", ""
		request(admin, "PUT", "/api/admin/settings", s, 200, csrf)
		checkUnchanged()
		if err := bootstrap.SeedDefaults(db); err != nil {
			t.Fatal(err)
		}
		checkUnchanged()
	})
	t.Run("设置保存及密码会话撤销", func(t *testing.T) {
		s, e := app.settings(context.Background())
		if e != nil {
			t.Fatal(e)
		}
		s.Intro = "已保存的个人简介"
		request(admin, "PUT", "/api/admin/settings", s, 200, csrf)
		raw := request(visitor, "GET", "/api/site", nil, 200, "")
		if !strings.Contains(string(raw), s.Intro) {
			t.Fatal("设置未公开更新")
		}
		request(admin, "PUT", "/api/admin/password", map[string]string{"current_password": "test-password-2026", "new_password": "new-password-2026"}, 200, csrf)
		request(admin, "GET", "/api/admin/me", nil, 401, "")
		request(admin, "POST", "/api/admin/login", map[string]string{"username": "tester", "password": "new-password-2026"}, 200, "")
	})
	t.Run("删除内容清理互动记录", func(t *testing.T) {
		var me map[string]string
		_ = json.Unmarshal(request(admin, "GET", "/api/admin/me", nil, 200, ""), &me)
		csrf = me["csrf_token"]
		request(admin, "DELETE", fmt.Sprintf("/api/admin/contents/%d", contentID), nil, 200, csrf)
		request(visitor, "GET", articlePath, nil, 404, "")
		for _, table := range []string{"content_likes", "content_views"} {
			var count int
			if e := db.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE content_id=?", contentID).Scan(&count); e != nil || count != 0 {
				t.Fatalf("%s 级联清理失败: %d %v", table, count, e)
			}
		}
	})
	t.Run("禁止收录及静态路由", func(t *testing.T) {
		raw := request(visitor, "GET", "/robots.txt", nil, 200, "")
		if !strings.Contains(string(raw), "Disallow: /") {
			t.Fatal("robots规则错误")
		}
		if e := os.WriteFile(filepath.Join(app.cfg.FrontendDir, "index.html"), []byte("<html>SPA</html>"), 0600); e != nil {
			t.Fatal(e)
		}
		request(visitor, "GET", "/", nil, 200, "")
		request(visitor, "GET", "/articles/42", nil, 200, "")
		request(visitor, "GET", "/missing.js", nil, 404, "")
		request(visitor, "POST", "/articles/42", nil, 405, "")
	})
}

func TestValidateContent(t *testing.T) {
	for _, c := range []model.Content{{Kind: "article", Status: "published"}, {Kind: "moment", Status: "draft"}, {Kind: "article", Title: "标题", Status: "draft", DemoURL: "javascript:alert(1)"}, {Kind: "article", Title: "标题", Status: "draft", CoverURL: "//evil.example/x"}} {
		if validateContent(&c) == nil {
			t.Fatalf("非法内容通过校验: %+v", c)
		}
	}
	c := model.Content{Kind: "moment", Status: "draft", Body: "日常记录"}
	if e := validateContent(&c); e != nil {
		t.Fatal(e)
	}
}

func TestMomentImages(t *testing.T) {
	for _, count := range []int{0, 1, 4, 9, 10} {
		c := model.Content{Kind: "moment", Status: "draft", Body: "**日常配文**", Title: "不再使用的标题", Label: "不再使用的标记"}
		for i := 0; i < count; i++ {
			c.Images = append(c.Images, fmt.Sprintf("/uploads/%d.png", i))
		}
		err := validateContent(&c)
		if (err == nil) != (count <= 9) {
			t.Fatalf("%d 张图片校验结果不正确: %v", count, err)
		}
		if c.Title != "" || c.Label != "" {
			t.Fatal("日常仍保留文章专属字段")
		}
	}
	for _, images := range [][]string{nil, {""}, {"javascript:alert(1)"}} {
		c := model.Content{Kind: "moment", Status: "draft", Images: images}
		if validateContent(&c) == nil {
			t.Fatalf("空日常或无效图片通过校验: %+v", c)
		}
	}
	c := model.Content{Kind: "moment", Status: "draft", Images: []string{"/uploads/image-only.png"}}
	if err := validateContent(&c); err != nil {
		t.Fatalf("纯图片日常应允许保存: %v", err)
	}
}

func TestSyncDue(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	morning := time.Date(2026, 11, 2, 3, 59, 0, 0, loc)
	if syncDue(morning, syncResult{}, 4, loc) {
		t.Fatal("计划时间前不应运行")
	}
	due := morning.Add(time.Minute)
	if !syncDue(due, syncResult{}, 4, loc) {
		t.Fatal("计划时刻应运行")
	}
	if syncDue(due, syncResult{At: due.Add(-time.Hour)}, 4, loc) {
		t.Fatal("同日已手动同步不应重跑")
	}
	if !syncDue(due.Add(8*time.Hour), syncResult{At: due.Add(-24 * time.Hour)}, 4, loc) {
		t.Fatal("当天晚些时候启动应补执行")
	}
}

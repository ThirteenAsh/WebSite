package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"
)

// settings 第 1 行是站点信息，第 2 行独立保存按展示顺序排列的时间线。
const timelineSettingsID = 2

type timelinePage struct {
	TitleFirst   string          `json:"titleFirst"`
	TitleSecond  string          `json:"titleSecond"`
	ScrollHint   string          `json:"scrollHint"`
	RibbonFirst  string          `json:"ribbonFirst"`
	RibbonSecond string          `json:"ribbonSecond"`
	Heading      string          `json:"heading"`
	Description  string          `json:"description"`
	Entries      []timelineEntry `json:"entries"`
}

type timelineEntry struct {
	Period string `json:"period"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	First  string `json:"first"`
	Second string `json:"second"`
}

func (a *Server) getTimeline(w http.ResponseWriter, r *http.Request) {
	page := timelinePage{TitleFirst: "PIECES OF", TitleSecond: "MY TIMELINE", ScrollHint: "向下滚动", Heading: "时间线", Description: "把那些值得记住的瞬间，按时光串起来。"}
	var raw json.RawMessage
	err := a.db.QueryRowContext(r.Context(), "SELECT payload FROM settings WHERE id=?", timelineSettingsID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		page.Entries = []timelineEntry{
			{"2006 – 2008", "最初的片段", "那时的记忆，藏在几张旧照片里。", "/timeline/hills.svg", "/timeline/kite.svg"},
			{"2019 – 2020", "屏幕里的新世界", "从第一行代码开始，把脑海中的想法一点点写出来。", "/timeline/night.svg", "/timeline/computer.svg"},
		}
	} else if err == nil {
		// 旧版只保存记录数组，读取时补齐开场文案。
		if len(raw) > 0 && raw[0] == '[' {
			err = json.Unmarshal(raw, &page.Entries)
		} else {
			err = json.Unmarshal(raw, &page)
		}
		if err != nil {
			serverError(w, err)
			return
		}
	} else {
		serverError(w, err)
		return
	}
	jsonResponse(w, 200, page)
}

func (a *Server) saveTimeline(w http.ResponseWriter, r *http.Request) {
	var page timelinePage
	if !decode(w, r, &page) {
		return
	}
	page.Heading = strings.TrimSpace(page.Heading)
	page.Description = strings.TrimSpace(page.Description)
	page.TitleFirst = strings.TrimSpace(page.TitleFirst)
	page.TitleSecond = strings.TrimSpace(page.TitleSecond)
	page.ScrollHint = strings.TrimSpace(page.ScrollHint)
	if utf8.RuneCountInString(page.TitleFirst) > 24 || utf8.RuneCountInString(page.TitleSecond) > 24 || utf8.RuneCountInString(page.ScrollHint) > 16 {
		fail(w, 400, "大标题每行最多 24 字，滚动提示最多 16 字")
		return
	}
	if !validURL(page.RibbonFirst, true) || !validURL(page.RibbonSecond, true) {
		fail(w, 400, "彩带图片地址无效")
		return
	}
	if utf8.RuneCountInString(page.Heading) > 20 || utf8.RuneCountInString(page.Description) > 60 {
		fail(w, 400, "开场标题最多 20 字，说明最多 60 字")
		return
	}
	entries := page.Entries
	if entries == nil {
		fail(w, 400, "时间线格式无效")
		return
	}
	for i := range entries {
		entry := &entries[i]
		entry.Period = strings.TrimSpace(entry.Period)
		entry.Title = strings.TrimSpace(entry.Title)
		entry.Body = strings.TrimSpace(entry.Body)
		if entry.Period == "" || entry.Title == "" || utf8.RuneCountInString(entry.Period) > 60 || utf8.RuneCountInString(entry.Title) > 100 || utf8.RuneCountInString(entry.Body) > 3000 {
			fail(w, 400, "请填写时间和标题，时间最多 60 字，标题最多 100 字，正文最多 3000 字")
			return
		}
		if !validURL(entry.First, true) || !validURL(entry.Second, true) {
			fail(w, 400, "时间线图片地址无效")
			return
		}
	}
	raw, err := json.Marshal(page)
	if err != nil {
		serverError(w, err)
		return
	}
	a.uploadMu.Lock()
	defer a.uploadMu.Unlock()
	if _, err = a.db.ExecContext(r.Context(), "INSERT INTO settings(id,payload) VALUES(?,?) ON DUPLICATE KEY UPDATE payload=?", timelineSettingsID, raw, raw); err != nil {
		serverError(w, err)
		return
	}
	jsonResponse(w, 200, page)
}

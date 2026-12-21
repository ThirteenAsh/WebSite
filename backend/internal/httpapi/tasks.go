package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"thirteenash/internal/model"
)

type taskContent struct {
	ID    int64  `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
}

func (a *Server) tasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start := time.Now()
	if e := a.db.PingContext(ctx); e != nil {
		fail(w, 503, "数据库连接失败")
		return
	}
	latency := time.Since(start).Milliseconds()
	dir, err := os.Stat(a.cfg.UploadDir)
	storage := err == nil && dir.IsDir()
	drafts := []taskContent{}
	rows, err := a.db.QueryContext(ctx, "SELECT id,kind,COALESCE(NULLIF(title,''),LEFT(body,40)) FROM contents WHERE status='draft' ORDER BY updated_at DESC")
	if err == nil {
		err = scanRows(rows, func() error {
			var item taskContent
			e := rows.Scan(&item.ID, &item.Kind, &item.Title)
			drafts = append(drafts, item)
			return e
		})
	}
	if err != nil {
		serverError(w, err)
		return
	}
	unused := []model.Upload{}
	rows, err = a.db.QueryContext(ctx, `SELECT `+uploadColumns+` FROM uploads u WHERE NOT EXISTS(SELECT 1 FROM contents c WHERE `+uploadReference+`) AND EXISTS(SELECT 1 FROM settings WHERE id=1 AND LOCATE(u.filename,CAST(payload AS CHAR))=0) ORDER BY u.created_at`)
	if err == nil {
		err = scanRows(rows, func() error { item, e := scanUpload(rows); unused = append(unused, item); return e })
	}
	if err != nil {
		serverError(w, err)
		return
	}
	var raw string
	var sync *syncResult
	err = a.db.QueryRowContext(ctx, "SELECT state_value FROM app_state WHERE state_key='github_sync'").Scan(&raw)
	if err == nil {
		err = json.Unmarshal([]byte(raw), &sync)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		serverError(w, err)
		return
	}
	jsonResponse(w, 200, map[string]any{"drafts": drafts, "unused": unused, "sync": sync, "storage": storage, "latency": latency})
}

package httpapi

import (
	"database/sql"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var crawler = regexp.MustCompile("(?i)bot|crawler|spider|slurp|preview")
var domainName = regexp.MustCompile("^[a-z0-9.-]{1,253}$")
var visitKey = regexp.MustCompile("^[a-f0-9]{32}$")

func agentInfo(ua string) (device, os, browser string) {
	ua = strings.ToLower(ua)
	match := func(choices ...string) string {
		for i := 0; i < len(choices); i += 2 {
			if strings.Contains(ua, choices[i]) {
				return choices[i+1]
			}
		}
		return "其他"
	}
	os = match("android", "Android", "iphone", "iOS", "ipad", "iOS", "windows", "Windows", "macintosh", "macOS", "linux", "Linux")
	browser = match("micromessenger", "微信", "edg", "Edge", "opr/", "Opera", "firefox", "Firefox", "fxios", "Firefox", "chrome", "Chrome", "crios", "Chrome", "safari", "Safari")
	device = "电脑"
	if strings.Contains(ua, "ipad") || os == "Android" && !strings.Contains(ua, "mobile") {
		device = "平板"
	} else if strings.Contains(ua, "mobile") || os == "iOS" {
		device = "手机"
	}
	return
}

func (a *Server) track(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Visit, Page, Source       string
		ID                        int64
		Seconds, Depth, Downloads int
		Github, Demo, Liked       bool
	}
	ok := func() { jsonResponse(w, 200, map[string]bool{"ok": true}) }
	hash := visitorHash(r)
	if hash == "" || crawler.MatchString(r.UserAgent()) {
		ok()
		return
	}
	ctx := r.Context()
	if c, e := r.Cookie("ash_session"); e == nil {
		var admin bool
		if a.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sessions WHERE token_hash=? AND expires_at>UTC_TIMESTAMP(6))", hashToken(c.Value)).Scan(&admin) != nil || admin {
			ok()
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if !decode(w, r, &v) {
		return
	}
	if !visitKey.MatchString(v.Visit) || v.Seconds < 0 || v.Seconds > 86400 || v.Depth < 0 || v.Depth > 100 || v.Downloads < 0 || v.Downloads > 10000 {
		fail(w, 400, "统计参数无效")
		return
	}
	var err error
	if v.Page == "" {
		// 累计值取最大值，离开页面时的补报和乱序请求不会重复累计。
		_, err = a.db.ExecContext(ctx, `UPDATE traffic SET seen=UTC_TIMESTAMP(6),
 seconds_read=GREATEST(seconds_read,LEAST(?,TIMESTAMPDIFF(SECOND,started,UTC_TIMESTAMP(6))+1)),
 depth=GREATEST(depth,?), github=github OR ?,demo=demo OR ?,downloads=GREATEST(downloads,?),
 liked=liked OR (? AND page='article' AND EXISTS(SELECT 1 FROM content_likes l WHERE l.content_id=traffic.content_id AND l.visitor_hash=traffic.visitor AND l.created_at>=traffic.started))
 WHERE visit=? AND visitor=?`, v.Seconds, v.Depth, v.Github, v.Demo, v.Downloads, v.Liked, v.Visit, hash)
	} else {
		var id any
		switch v.Page {
		case "home", "projects", "articles", "moments", "search":
		case "project", "article", "moment", "card":
			kind := v.Page
			if kind == "card" {
				kind = "project"
			}
			var found int64
			err = a.db.QueryRowContext(ctx, "SELECT id FROM contents WHERE id=? AND kind=? AND status='published'", v.ID, kind).Scan(&found)
			if err == sql.ErrNoRows {
				ok()
				return
			}
			if err != nil {
				serverError(w, err)
				return
			}
			id = found
		default:
			fail(w, 400, "页面无效")
			return
		}
		if !domainName.MatchString(v.Source) || net.ParseIP(v.Source) != nil {
			v.Source = "直接 / 未知"
		}
		device, os, browser := agentInfo(r.UserAgent())
		_, err = a.db.ExecContext(ctx, `INSERT INTO traffic(visit,visitor,page,content_id,source,device,os,browser) VALUES(?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE visit=visit`, v.Visit, hash, v.Page, id, v.Source, device, os, browser)
	}
	if err != nil {
		serverError(w, err)
		return
	}
	ok()
}

type point struct {
	Label string `json:"label"`
	PV    int    `json:"pv"`
	UV    int    `json:"uv"`
}
type ranking struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	ArticleCode string `json:"article_code,omitempty"`
	Kind        string `json:"kind"`
	Views       int    `json:"views"`
	Exposures   int    `json:"exposures"`
	Github      int    `json:"github"`
	Demo        int    `json:"demo"`
	Downloads   int    `json:"downloads"`
	Seconds     int    `json:"seconds"`
	Depth       [4]int `json:"depth"`
	Liked       int    `json:"liked"`
}
type activity struct {
	At      string `json:"at"`
	Page    string `json:"page"`
	Title   string `json:"title"`
	Source  string `json:"source"`
	Browser string `json:"browser"`
	OS      string `json:"os"`
}

func scanRows(rows *sql.Rows, fn func() error) error {
	defer rows.Close()
	for rows.Next() {
		if err := fn(); err != nil {
			return err
		}
	}
	return rows.Err()
}
func (a *Server) traffic(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	days := intQuery(r, "days", 7, 1, 90)
	now := time.Now().In(time.FixedZone("CST", 8*3600))
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UTC()
	start := today.AddDate(0, 0, 1-days)
	var pv, uv, active, likes int
	err := a.db.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(DISTINCT visitor),
 (SELECT COUNT(DISTINCT visitor) FROM traffic WHERE seen>=UTC_TIMESTAMP()-INTERVAL 5 MINUTE AND page<>'card'),
 (SELECT COUNT(*) FROM content_likes WHERE created_at>=?)
 FROM traffic WHERE started>=? AND page<>'card'`, today, today).Scan(&pv, &uv, &active, &likes)
	if err != nil {
		serverError(w, err)
		return
	}
	size, step, layout := days, 86400, "01/02"
	if days == 1 {
		size, step, layout = now.Hour()+1, 3600, "15:04"
	}
	trend := make([]point, size)
	for i := range trend {
		trend[i].Label = start.In(now.Location()).Add(time.Duration(i*step) * time.Second).Format(layout)
	}
	rows, err := a.db.QueryContext(ctx, `SELECT TIMESTAMPDIFF(SECOND,?,started) DIV ?,COUNT(*),COUNT(DISTINCT visitor) FROM traffic WHERE started>=? AND page<>'card' GROUP BY 1`, start, step, start)
	if err == nil {
		err = scanRows(rows, func() error {
			var i, p, u int
			if e := rows.Scan(&i, &p, &u); e != nil {
				return e
			}
			if i >= 0 && i < size {
				trend[i].PV = p
				trend[i].UV = u
			}
			return nil
		})
	}
	if err != nil {
		serverError(w, err)
		return
	}
	recent := []activity{}
	rows, err = a.db.QueryContext(ctx, `SELECT DATE_FORMAT(t.started+INTERVAL 8 HOUR,'%m/%d %H:%i'),t.page,IFNULL(c.title,''),t.source,t.browser,t.os FROM traffic t LEFT JOIN contents c ON t.content_id=c.id WHERE page<>'card' ORDER BY t.started DESC LIMIT 8`)
	if err == nil {
		err = scanRows(rows, func() error {
			var x activity
			e := rows.Scan(&x.At, &x.Page, &x.Title, &x.Source, &x.Browser, &x.OS)
			recent = append(recent, x)
			return e
		})
	}
	if err != nil {
		serverError(w, err)
		return
	}
	ranks := []ranking{}
	rows, err = a.db.QueryContext(ctx, `SELECT c.id,COALESCE(NULLIF(c.title,''),LEFT(c.body,32)),c.kind,SUM(t.page<>'card'),COUNT(*),SUM(t.github),SUM(t.demo),SUM(t.downloads),SUM(t.seconds_read),SUM(t.depth>=25),SUM(t.depth>=50),SUM(t.depth>=75),SUM(t.depth=100),SUM(t.liked AND t.depth=100),COALESCE(c.article_code,'')
 FROM traffic t JOIN contents c ON c.id=t.content_id WHERE t.started>=? AND c.status='published' GROUP BY c.id ORDER BY 4 DESC,5 DESC,c.id`, start)
	if err == nil {
		err = scanRows(rows, func() error {
			var x ranking
			e := rows.Scan(&x.ID, &x.Title, &x.Kind, &x.Views, &x.Exposures, &x.Github, &x.Demo, &x.Downloads, &x.Seconds, &x.Depth[0], &x.Depth[1], &x.Depth[2], &x.Depth[3], &x.Liked, &x.ArticleCode)
			ranks = append(ranks, x)
			return e
		})
	}
	if err != nil {
		serverError(w, err)
		return
	}
	groups := map[string]map[string]int{}
	for _, field := range []string{"device", "browser", "os", "source"} {
		groups[field] = map[string]int{}
		rows, err = a.db.QueryContext(ctx, "SELECT "+field+",COUNT(*) FROM traffic WHERE started>=? AND page<>'card' GROUP BY 1", start)
		if err == nil {
			err = scanRows(rows, func() error {
				var label string
				var n int
				e := rows.Scan(&label, &n)
				groups[field][label] = n
				return e
			})
		}
		if err != nil {
			serverError(w, err)
			return
		}
	}
	jsonResponse(w, 200, map[string]any{"pv": pv, "uv": uv, "active": active, "likes": likes, "trend": trend, "recent": recent, "ranks": ranks, "groups": groups, "time": now.Format("15:04:05")})
}

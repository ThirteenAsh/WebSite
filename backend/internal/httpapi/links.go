package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Only dial public IPv4 addresses on standard web ports, including after redirects.
// Resolve once and connect to the checked address, never to the hostname again.
func publicIP(ip netip.Addr) bool {
	if !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, block := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "168.63.129.16/32"} {
		if netip.MustParsePrefix(block).Contains(ip) {
			return false
		}
	}
	return true
}
func dialExternal(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, e := net.SplitHostPort(address)
	if e != nil || (port != "80" && port != "443") {
		return nil, errors.New("unsupported port")
	}
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
	if e != nil {
		return nil, e
	}
	for _, ip := range ips {
		if publicIP(ip.Unmap()) {
			return (&net.Dialer{}).DialContext(ctx, "tcp4", net.JoinHostPort(ip.Unmap().String(), port))
		}
	}
	return nil, errors.New("not public")
}

type issue struct {
	taskContent
	URL    string `json:"url"`
	Reason string `json:"reason"`
}

var webLink = regexp.MustCompile(`https?://[^[:space:]<>"'\]\)]+`)

func (a *Server) checkLinks(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 22*time.Second)
	defer cancel()
	links := map[string][]taskContent{}
	add := func(raw string, c taskContent) {
		for _, u := range webLink.FindAllString(raw, -1) {
			if req, e := http.NewRequest("HEAD", u, nil); e == nil && req.URL.User == nil && req.URL.Host != "" && !strings.EqualFold(req.URL.Host, r.Host) {
				links[u] = append(links[u], c)
			}
		}
	}
	s, err := a.settings(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	add(strings.Join([]string{s.GitHubURL, s.ProfileBody, s.About, s.ICPURL, s.PoliceURL}, "\n"), taskContent{Title: "站点设置"})
	rows, err := a.db.QueryContext(ctx, `SELECT id,kind,title,CONCAT_WS(' ',body,COALESCE(NULLIF(JSON_UNQUOTE(JSON_EXTRACT(repo_overrides,'$.url')),'null'),repo_url),demo_url,docs_url,release_url) FROM contents LEFT JOIN project_software s ON s.content_id=contents.id LEFT JOIN project_github g ON g.content_id=contents.id WHERE status='published'`)
	if err == nil {
		err = scanRows(rows, func() error {
			var x taskContent
			var raw string
			if e := rows.Scan(&x.ID, &x.Kind, &x.Title, &raw); e != nil {
				return e
			}
			add(raw, x)
			return nil
		})
	}
	if err != nil {
		serverError(w, err)
		return
	}
	client := &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{DialContext: dialExternal, DisableKeepAlives: true}, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 4 || req.URL.User != nil {
			return http.ErrUseLastResponse
		}
		req.Header.Del("Referer")
		return nil
	}}
	jobs := make(chan string)
	var wg sync.WaitGroup
	var mu sync.Mutex
	issues := []issue{}
	checked := 0
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				req, _ := http.NewRequestWithContext(ctx, "HEAD", u, nil)
				resp, e := client.Do(req)
				reason := "未能验证"
				if e == nil {
					resp.Body.Close()
					switch resp.StatusCode {
					case 404, 410:
						reason = fmt.Sprintf("已失效 · %d", resp.StatusCode)
					default:
						if resp.StatusCode >= 200 && resp.StatusCode < 300 {
							reason = ""
						} else {
							reason = fmt.Sprintf("待核实 · %d", resp.StatusCode)
						}
					}
				}
				mu.Lock()
				checked++
				if reason != "" {
					seen := map[int64]bool{}
					for _, c := range links[u] {
						if !seen[c.ID] {
							issues = append(issues, issue{c, u, reason})
							seen[c.ID] = true
						}
					}
				}
				mu.Unlock()
			}
		}()
	}
	for u := range links {
		if ctx.Err() != nil {
			break
		}
		jobs <- u
	}
	close(jobs)
	wg.Wait()
	jsonResponse(w, 200, map[string]any{"issues": issues, "total": len(links), "checked": checked})
}

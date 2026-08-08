package gamerant

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"opengachacodes/internal/domain"
)

const page = `<div class="article-body">
<table><thead>
<tr><th scope=row><p>NTE 1.3 Livestream Codes</p></th><th scope=col><p>Reward</p></th></tr>
<tr><th scope=row><p>FOGDENGAME</p></th><td><ul><li>Annulith x100</li><li>Beetle Coin x4000</li><p> </p></ul></td></tr>
<tr><th colspan=2 scope=row><p><a href="https://gamerant.com/other/">Other NTE Codes</a></p></th></tr>
<tr><th scope=row><p>ZANKOU0819</p></th><td><ul><li>Fons x50000</li></ul></td></tr>
</thead><tbody></tbody></table>
<table><thead><tr><th><p>Location</p></th><th><p>Timezone</p></th><th><p>NTE 1.3 Livestream Time</p></th></tr></thead>
<tbody><tr><td><p>London</p></td><td><p>BST (UTC+1)</p></td><td><p>August 8, 2026, 12:30 PM</p></td></tr></tbody></table>
</div>`

func TestParseHTMLReadsCodeTableOnly(t *testing.T) {
	now := time.Date(2026, 8, 8, 0, 0, 0, 0, time.UTC)
	candidates, err := parseHTML(page, "test", now)
	if err != nil || len(candidates) != 2 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	first := candidates[0]
	if first.Code != "FOGDENGAME" || first.GameSlug != "nte" || first.Status != domain.StatusActive || first.SourceID != "nte-gamerant" {
		t.Fatalf("candidate=%+v", first)
	}
	if first.Rewards[0] != "Annulith ×100" || first.Rewards[1] != "Beetle Coin ×4,000" {
		t.Fatalf("rewards=%+v", first.Rewards)
	}
	if candidates[1].Code != "ZANKOU0819" {
		t.Fatalf("candidate=%+v", candidates[1])
	}
}

func TestParseHTMLWithoutCodeTable(t *testing.T) {
	if _, err := parseHTML(`<table><tr><th>Location</th><th>Time</th></tr></table>`, "test", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestCollectUsesPageProvenance(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Header.Get("User-Agent") != "test-agent" {
			t.Errorf("user agent=%q", request.Header.Get("User-Agent"))
		}
		_, _ = io.WriteString(response, page)
	}))
	defer server.Close()

	candidates, err := (&Source{Client: server.Client(), PageURL: server.URL, UserAgent: "test-agent"}).Collect(t.Context())
	if err != nil || len(candidates) != 2 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if !strings.HasPrefix(candidates[0].SourceURL, server.URL) {
		t.Fatalf("source URL=%q", candidates[0].SourceURL)
	}
}

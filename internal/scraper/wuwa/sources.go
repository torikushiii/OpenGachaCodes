package wuwa

import (
	"net/http"

	"opengachacodes/internal/scraper"
	"opengachacodes/internal/scraper/wuwa/fandom"
	"opengachacodes/internal/scraper/wuwa/game8"
	"opengachacodes/internal/scraper/wuwa/wikigg"
)

func Sources(client *http.Client, userAgent string) []scraper.Source {
	return []scraper.Source{
		// Keep the wiki's precise Pacific expiry when community sources agree.
		&wikigg.Source{Client: client, UserAgent: userAgent},
		&game8.Source{Client: client, UserAgent: userAgent},
		&fandom.Source{Client: client, UserAgent: userAgent},
	}
}

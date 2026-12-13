package petitplanet

import (
	"net/http"

	"opengachacodes/internal/scraper"
	"opengachacodes/internal/scraper/petitplanet/game8"
)

func Sources(client *http.Client, userAgent string) []scraper.Source {
	return []scraper.Source{
		&game8.Source{Client: client, UserAgent: userAgent},
	}
}

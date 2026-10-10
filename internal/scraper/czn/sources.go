package czn

import (
	"net/http"

	"opengachacodes/internal/scraper"
	"opengachacodes/internal/scraper/czn/game8"
)

func Sources(client *http.Client, userAgent string) []scraper.Source {
	return []scraper.Source{
		&game8.Source{Client: client, UserAgent: userAgent},
	}
}

package hoyolab

import (
	"opengachacodes/internal/domain"
	"testing"
	"time"
)

func TestParseBetweenCampaigns(t *testing.T) {
	var payload apiResponse
	payload.Data.Modules = []module{{Type: 1}, {Type: 3}, {Type: 4}}
	if codes, err := parse(payload, "test", time.Now()); err != nil || len(codes) != 0 {
		t.Fatalf("guide only: codes=%v err=%v", codes, err)
	}
	payload.Data.Modules = []module{{Type: 7, ExchangeGroup: &exchangeGroup{
		Bonuses: []bonus{{ExchangeCode: "OLD", CodeStatus: "OFF"}},
	}}}
	if codes, err := parse(payload, "test", time.Now()); err != nil || len(codes) != 0 {
		t.Fatalf("inactive codes: codes=%v err=%v", codes, err)
	}
}

func TestParseMalformedModules(t *testing.T) {
	for _, modules := range [][]module{nil, {{}}, {{Type: 7}}, {{ExchangeGroup: &exchangeGroup{}}}} {
		var payload apiResponse
		payload.Data.Modules = modules
		if _, err := parse(payload, "test", time.Now()); err == nil {
			t.Errorf("expected error for modules=%+v", modules)
		}
	}
}

func TestParseActiveCodesAndRewards(t *testing.T) {
	p := apiResponse{}
	p.Data.Modules = []module{{ExchangeGroup: &exchangeGroup{Bonuses: []bonus{{ExchangeCode: "RAIL1234", CodeStatus: "ON", Region: "global", IconBonuses: []iconBonus{{BonusNum: 50, IconURL: "https://x/unknown_hash.png"}}}, {ExchangeCode: "CN1234", CodeStatus: "ON", Region: "CN"}, {ExchangeCode: "OFF1234", CodeStatus: "OFF", Region: "global"}}}}}
	got, e := parse(p, "test", time.Now())
	if e != nil || len(got) != 1 || got[0].GameSlug != "starrail" || got[0].Status != domain.StatusActive || got[0].Rewards[0] != "Unknown reward (unknown_hash) ×50" {
		t.Fatalf("got=%+v err=%v", got, e)
	}
}

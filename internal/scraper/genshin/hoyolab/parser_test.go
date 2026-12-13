package hoyolab

import (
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

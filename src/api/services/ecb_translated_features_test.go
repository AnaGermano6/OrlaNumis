package services

import (
	"context"
	"errors"
	"testing"
	"time"
)

// translatedECBClient serves a year's page in English and in Portuguese.
type translatedECBClient struct {
	year  int
	en    []byte
	pt    []byte
	ptErr error
}

func (c translatedECBClient) CommemorativePage(_ context.Context, year int) ([]byte, error) {
	if year != c.year {
		return nil, errors.New("ecb page: status 404")
	}
	return c.en, nil
}

func (c translatedECBClient) TranslatedCommemorativePage(_ context.Context, year int, lang string) ([]byte, error) {
	if year != c.year || lang != "pt" {
		return nil, errors.New("ecb page: status 404")
	}
	return c.pt, c.ptErr
}

const (
	ecbEnglish2026 = `<div class="box"><img src="comm_2026/France_02_resize540p.jpg" alt=""><h3>France</h3>
<p><strong>Feature:</strong> 400 years of the French Navy</p><p><strong>Issuing date:</strong> June 2026</p></div>
<div class="box"><img src="comm_2026/Malta_02_resize540p.jpg" alt=""><h3>Malta</h3>
<p><strong>Feature:</strong> Il-kelb tal-fenek</p><p><strong>Issuing date:</strong> June 2026</p></div>`
	// The Portuguese page has the same images; here it lacks Malta's coin.
	ecbPortuguese2026 = `<div class="box"><img src="comm_2026/France_02_resize540p.jpg" alt=""><h3>França</h3>
<p><strong>Desenho:&nbsp;</strong>400 anos da Marinha&nbsp;Francesa</p><p><strong>Data de emissão:</strong> junho de 2026</p></div>`
)

func TestParseEcbFeatures_ByImage(t *testing.T) {
	features := ParseEcbFeatures([]byte(ecbPortuguese2026), 2026, "pt")
	france := ecbBaseURL + "/euro/coins/comm/html/comm_2026/France_02_resize540p.jpg"
	if len(features) != 1 || features[france] != "400 anos da Marinha Francesa" {
		t.Fatalf("features = %+v", features)
	}
	if got := ParseEcbFeatures([]byte(ecbPortuguese2026), 2026, "de"); len(got) != 0 {
		t.Fatalf("a language not read gives %+v", got)
	}
}

func TestEcbCommemoratives_FeaturesInPortuguese(t *testing.T) {
	svc := newTestEcbService(t, translatedECBClient{year: 2026, en: []byte(ecbEnglish2026), pt: []byte(ecbPortuguese2026)})
	photos, err := svc.Commemoratives(context.Background(), 2026)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][2]string{}
	for _, photo := range photos {
		got[photo.Country] = [2]string{photo.Feature, photo.FeaturePT}
	}
	// Each coin keeps its English feature; the Portuguese one comes by its
	// image, and a coin the Portuguese page lacks has none.
	if got["France"] != [2]string{"400 years of the French Navy", "400 anos da Marinha Francesa"} || got["Malta"] != [2]string{"Il-kelb tal-fenek", ""} {
		t.Fatalf("photos = %+v", photos)
	}
}

func TestEcbCommemoratives_WithoutThePortuguesePage(t *testing.T) {
	svc := newTestEcbService(t, translatedECBClient{year: 2026, en: []byte(ecbEnglish2026), ptErr: errors.New("offline")})
	photos, err := svc.Commemoratives(context.Background(), 2026)
	if err != nil || len(photos) != 2 {
		t.Fatalf("photos = %+v, err = %v", photos, err)
	}
	for _, photo := range photos {
		if photo.FeaturePT != "" {
			t.Fatalf("%s has a Portuguese feature: %q", photo.Country, photo.FeaturePT)
		}
	}
}

func TestEcbReleases_TitleInPortuguese(t *testing.T) {
	ecb := newTestEcbService(t, translatedECBClient{year: 2026, en: []byte(ecbEnglish2026), pt: []byte(ecbPortuguese2026)})
	releases := NewCoinReleasesService(ecb)
	releases.now = func() time.Time { return time.Date(2026, 10, 13, 0, 0, 0, 0, time.UTC) }

	titles := map[string][2]string{}
	for _, release := range releases.Releases(context.Background())[0].Releases {
		titles[release.Country] = [2]string{release.Title, release.TitlePT}
	}
	if titles["FR"] != [2]string{"400 years of the French Navy", "400 anos da Marinha Francesa"} || titles["MT"] != [2]string{"Il-kelb tal-fenek", ""} {
		t.Fatalf("titles = %+v", titles)
	}
}

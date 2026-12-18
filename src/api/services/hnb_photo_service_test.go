package services

import (
	"fmt"
	"strings"
	"testing"
)

// hnbTestEntry is a coin on the HNB's page of commemorative €2 coins: a link with
// its picture (whose title breaks on inner quotes, as the page's do), its
// name and the date it was issued.
func hnbTestEntry(uuid, name, issued string) string {
	return fmt.Sprintf(`<div class="entry-container">
<div class="novac-adt-img-container nr-1-4"><a href="https://www.hnb.hr/en/-/x"><img class="novac-adt-img" src="/c/document_library/get_file?uuid=%s&groupId=20182&width=150" title="%s" alt="%s"/></a></div>
<div class="article-linebanner nr-3-4"><h4 class="title"><a href="https://www.hnb.hr/en/-/x">%s</a></h4>
<h5 class="attributes"><span>Prigodne eurokovanice,</span><span>&nbsp;%s</span></h5></div></div>`, uuid, name, name, name, issued)
}

const (
	hnbVukovar = "0ba9eb10-c77a-5384-070c-c1e9ff206574"
	hnbHRT     = "58072707-f053-d9e3-9b7d-43565c681898"
	hnbPula    = "f79b6505-a322-e815-a8e8-46ac6913f9b5"
)

func hnbTestPicture(uuid string) string {
	return "https://www.hnb.hr/c/document_library/get_file?uuid=" + uuid + "&groupId=20182"
}

var hnbTestPage = []byte(`<h2 class="article-title">Commemorative euro coins</h2>` +
	hnbTestEntry(hnbVukovar, "Commemorative 2-euro coin “City of Vukovar”", "21/9/2026") +
	hnbTestEntry(hnbHRT, `Commemorative 2-euro coin "100 Years of the Croatian Radio and Television"`, "14/5/2026") +
	hnbTestEntry(hnbPula, `Commemorative 2-euro coin "City of Pula – Arena"`, "22/10/2025") +
	`<div class="entry-container"><h4>Commemorative euro coins</h4><h5>Prigodne eurokovanice</h5></div>`)

// The page gives each €2 coin's name, year, words and picture in full.
func TestParseHNBTwoEuroCoins(t *testing.T) {
	got := []string{}
	for _, coin := range ParseHNBTwoEuroCoins(hnbTestPage) {
		got = append(got, fmt.Sprintf("%s|%d|%g|%v|%s", coin.Title, coin.Year, coin.Value, coin.Words, coin.Reverse))
	}
	want := []string{
		"Commemorative 2-euro coin “City of Vukovar”|2026|2|[city vukovar]|" + hnbTestPicture(hnbVukovar),
		`Commemorative 2-euro coin "100 Years of the Croatian Radio and Television"|2026|2|[years croatian radio television]|` + hnbTestPicture(hnbHRT),
		`Commemorative 2-euro coin "City of Pula – Arena"|2025|2|[city pula arena]|` + hnbTestPicture(hnbPula),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("coins =\n%s", strings.Join(got, "\n"))
	}
}

// Croatia's €2 releases get the picture of the coin named alike; those with
// the ECB's photo keep it.
func TestHNBPhotoService_WithPhotos(t *testing.T) {
	client := &fakeRoyalMintClient{pages: map[string][]byte{hnbTwoEuroPath: hnbTestPage}}
	service := NewHNBPhotoService(client, newTestRoyalMintCache(t))
	service.Coins()
	service.loads.Wait()
	release := func(title, from, photo string) CoinRelease {
		return CoinRelease{Country: "HR", Title: title, FaceValue: 2, From: from, ImageURL: photo}
	}
	ecb := "https://www.ecb.europa.eu/euro/coins/comm/shared/img/2025/hr_pula.jpg"
	releases := service.WithPhotos([]CoinRelease{
		release("City of Vukovar", "2026-09", "numista"),
		release("Croatian Radiotelevision", "2026-05", ""),
		release("City of Pula - Arena", "2025-10", ecb),
		release("Nikola Tesla", "2026-11", "numista"),
		{Country: "HR", Title: "City of Vukovar", FaceValue: 10, From: "2026-09", ImageURL: "numista"},
	}, nil)
	want := []string{hnbTestPicture(hnbVukovar), hnbTestPicture(hnbHRT), ecb, "numista", "numista"}
	for i, release := range releases {
		if release.ImageURL != want[i] {
			t.Errorf("%s: photo %q, want %q", release.Title, release.ImageURL, want[i])
		}
	}
}

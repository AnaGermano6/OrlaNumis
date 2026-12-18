package services

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// fnmtPage is a coin's page in the FNMT's shop: its name, the description of
// its sides, its specifications and its photos, numbered from 01.
func fnmtPage(number, title, description, value, metal string) []byte {
	photos := ""
	for _, n := range []string{"01", "02", "03"} {
		photos += fmt.Sprintf(`<img src="/fnmttv/medias/%s%s-515Wx515H?context=bWFz%s" alt="%s_%s.jpg"><img src="/fnmttv/medias/%s%s-1200Wx1200H?context=big" alt="">`, n, number, n, number, n, n, number)
	}
	return []byte(fmt.Sprintf(`<h1 class="name">%s<span class="sku">ID</span> %s</h1>%s<div class="description">Compartir %s</div>
<h3>Especificaciones</h3><table><tr><td>Métrica</td><td>8 Reales</td></tr><tr><td>Año Emisión</td><td>2026</td></tr>
<tr><td>Valor Facial (Euro)</td><td>%s</td></tr><tr><td>Metal</td><td>%s</td></tr></table>`, title, number, photos, description, value, metal))
}

func fnmtPhoto(n, number string) string {
	return "https://tienda.fnmt.es/fnmttv/medias/" + n + number + "-515Wx515H?context=bWFz" + n
}

const (
	fnmtSaavedra  = "/fnmttv/fnmt/es/Productos/Monedas/Web/250-ANIV-EEUU/250-ANIV.-EEUU---FCO.-SAAVEDRA-8-REALES/p/92967015"
	fnmtAlmudena  = "/fnmttv/fnmt/es/Productos/Monedas/ALMUDENA-GRANDES-%282026%29-8-REALES/p/92967010"
	fnmtBazan     = "/fnmttv/fnmt/es/Productos/Monedas/V-CENT-ALVARO-DE-BAZAN-%282026%29-4-REALES/p/92967031"
	fnmtIbanezSet = "/fnmttv/fnmt/es/Productos/Monedas/Novedades/COLECCION-COMPLETA-IBA%C3%91EZ-2026/p/92967060"
	fnmtCanje     = "/fnmttv/fnmt/es/Productos/Monedas/CANJE-60-EURO-2026-ACADEMIA-DEL-AIRE/p/32960026"
)

var fnmtTestPages = map[string][]byte{
	fnmtSaavedra: fnmtPage("92967015", "250 ANIV. EEUU - FCO. SAAVEDRA 8 REALES",
		"En el anverso de esta pieza se reproduce un retrato anónimo de Francisco de Saavedra y Sangronis. En el reverso de esta pieza se reproduce una imagen de la Batalla de Yorktown.", "10", "Plata"),
	fnmtAlmudena: fnmtPage("92967010", "ALMUDENA GRANDES (2026) 8 REALES",
		"En el anverso se reproduce el retrato de Su Majestad el Rey Felipe VI. En el reverso se reproduce un retrato de la escritora Almudena Grandes.", "10", "Plata"),
	fnmtBazan: fnmtPage("92967031", "V CENT. ALVARO DE BAZAN (2026) 4 REALES",
		"En el reverso se reproducen un retrato de Álvaro de Bazán y Guzmán. En el anverso se reproduce en colores el escudo de armas.", "5", "Plata"),
	fnmtIbanezSet: fnmtPage("92967060", "COLECCION COMPLETA IBAÑEZ 2026", "Nueve monedas.", "1.5", "Cobre"),
	fnmtCanje:     fnmtPage("32960026", "CANJE 60 EURO 2026 ACADEMIA DEL AIRE - PRINCESA LEONOR", "", "60", "Plata"),
}

// The shop's list links each coin's page once.
func TestParseFNMTList(t *testing.T) {
	list := []byte(`<a class="thumb" href="` + fnmtSaavedra + `"><img></a><a class="name" href="` + fnmtSaavedra + `"> X</a>` +
		`<a class="name" href="` + fnmtAlmudena + `"> Y</a><a class="name" href="` + fnmtSaavedra + `"> X</a>`)
	if paths := ParseFNMTList(list); strings.Join(paths, " ") != fnmtSaavedra+" "+fnmtAlmudena {
		t.Fatalf("paths = %v", paths)
	}
}

// A coin's page gives its name, year, value, metal, the words that tell it
// apart and the photo of its design: the first, or the second where the
// first side it describes is the King's. Sets, and coins to exchange, none.
func TestParseFNMTCoin(t *testing.T) {
	got := []string{}
	for _, path := range []string{fnmtSaavedra, fnmtAlmudena, fnmtBazan, fnmtIbanezSet, fnmtCanje} {
		coin := ParseFNMTCoin(fnmtTestPages[path], path)
		got = append(got, fmt.Sprintf("%s|%d|%g|%s|%v|%s", coin.Title, coin.Year, coin.Value, coin.Metal, coin.Words, coin.Reverse))
	}
	want := []string{
		"250 ANIV. EEUU - FCO. SAAVEDRA 8 REALES|2026|10|silver|[fco saavedra]|" + fnmtPhoto("01", "92967015"),
		"ALMUDENA GRANDES (2026) 8 REALES|2026|10|silver|[almudena grandes]|" + fnmtPhoto("02", "92967010"),
		"V CENT. ALVARO DE BAZAN (2026) 4 REALES|2026|5|silver|[alvaro bazan]|" + fnmtPhoto("01", "92967031"),
		"|0|0||[]|", "|0|0||[]|",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("coins =\n%s", strings.Join(got, "\n"))
	}
}

// Spain's releases get the photo of the coin whose name names theirs, or
// theirs its, most; of the shop's only coin of their kind; else none.
func TestWithFNMTPhotos(t *testing.T) {
	coin := func(number, title string, value float64, metal string) mintShopCoin {
		return mintShopCoin{Number: number, Title: title, Year: 2026, Value: value, Metal: metal, Words: coinNameWords(title), Reverse: "photo-" + number}
	}
	coins := []mintShopCoin{
		coin("14", "250 ANIV. EEUU - B. DE GALVEZ 8 REALES", 10, ReleaseMetalSilver),
		coin("15", "250 ANIV. EEUU - FCO. SAAVEDRA 8 REALES", 10, ReleaseMetalSilver),
		coin("16", "250 ANIV. EEUU - REINA ISABEL 8 REALES", 10, ReleaseMetalSilver),
		coin("02", "AÑO GAUDÍ - PARQUE GÜELL 8 REALES", 10, ReleaseMetalSilver),
		coin("03", "AÑO GAUDÍ - CASA MILÁ 8 REALES", 10, ReleaseMetalSilver),
		coin("28", "V Cº CONSEJO DE ESTADO (2026) 8 REALES", 10, ReleaseMetalSilver),
		coin("19", "250 ANIV. EEUU - CINCUENTÍN", 50, ReleaseMetalSilver),
		coin("24", "250 ANIV. EEUU - 4 ESCUDOS", 200, ReleaseMetalGold),
		coin("31", "V CENT. ALVARO DE BAZAN (2026) 4 REALES", 5, ReleaseMetalSilver),
		coin("70", "CAMPEONES DEL MUNDIAL FIFA 2026", 5, ReleaseMetalSilver),
	}
	release := func(title string, value float64) CoinRelease {
		return CoinRelease{Country: "ES", Title: title, FaceValue: value, From: "2026-01", ImageURL: "numista"}
	}
	releases := withFNMTPhotos([]CoinRelease{
		release("General Bernardo de Gálvez", 10),
		release("Francisco de Saavedra y Sangronis", 10),
		release("Isabella I of Castile", 10),
		release("Gaudí Centenary - Park Güell", 10),
		release("Gaudí Centenary - Casa Milà", 10),
		release("Isabella I of Castile", 200),
		release("The Thirteen Salutes", 50),
		release("Álvaro de Bazán", 5),
		// Named in English by a coin named in Spanish.
		release("Council of State", 10),
		release("2026 FIFA World Cup - Spain champion", 5),
		// Named by no coin, and of a kind of several coins.
		release("Gaudí Centenary - La Sagrada Familia", 10),
		// Of a value the shop has none of.
		release("Mortadelo", 1.5),
		{Country: "PT", Title: "Álvaro de Bazán", FaceValue: 5, From: "2026-01", ImageURL: "numista"},
	}, coins, nil)
	want := []string{"photo-14", "photo-15", "photo-16", "photo-02", "photo-03", "photo-24", "photo-19", "photo-31",
		"photo-28", "photo-70", "numista", "numista", "numista"}
	for i, release := range releases {
		if release.ImageURL != want[i] {
			t.Errorf("%s %g: photo %q, want %q", release.Title, release.FaceValue, release.ImageURL, want[i])
		}
	}
	if !sameNameWord("isabel", "isabella") || !sameNameWord("academia", "academy") || sameNameWord("parque", "park") || sameNameWord("general", "generic") {
		t.Fatal("sameNameWord")
	}
}

// The shop is read year by year, page after page until one shows nothing
// new, each coin's page once; then kept in the cache.
func TestFNMTPhotoService_ReadsInTheBackground(t *testing.T) {
	list := func(paths ...string) []byte {
		page := ""
		for _, path := range paths {
			page += `<a class="name" href="` + path + `"> x</a>`
		}
		return []byte(page)
	}
	pages := map[string][]byte{
		fmt.Sprintf(fnmtListPath, 2025, 0): list(),
		fmt.Sprintf(fnmtListPath, 2026, 0): list(fnmtSaavedra, fnmtAlmudena, fnmtIbanezSet),
		fmt.Sprintf(fnmtListPath, 2026, 1): list(fnmtBazan, fnmtCanje),
		fmt.Sprintf(fnmtListPath, 2026, 2): list(),
	}
	for path, page := range fnmtTestPages {
		pages[path] = page
	}
	client := &fakeRoyalMintClient{pages: pages}
	cache := newTestRoyalMintCache(t)
	service := NewFNMTPhotoService(client, cache)
	service.now = func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	service.Coins()
	service.loads.Wait()
	if coins, version := service.Coins(); len(coins) != 3 || version != 1 || len(client.asked) != 9 {
		t.Fatalf("coins = %+v, version %d, asked %v", coins, version, client.asked)
	}
	again := NewFNMTPhotoService(&fakeRoyalMintClient{pages: map[string][]byte{}}, cache)
	again.now = service.now
	again.Coins()
	again.loads.Wait()
	if coins, _ := again.Coins(); len(coins) != 3 {
		t.Fatalf("from the cache = %+v", coins)
	}
}

// A coin named in Spanish goes to the release named in English: the shop's
// "CONSEJO DE ESTADO" to the "Council of State", its "CAMPEONES DEL MUNDIAL"
// to the "World Cup - Spain champion"; a coin of another face value to none.
func TestWithFNMTPhotos_InEnglish(t *testing.T) {
	coin := func(title string, value float64, photo string) mintShopCoin {
		return mintShopCoin{Title: title, Year: 2026, Value: value, Metal: ReleaseMetalSilver, Words: coinNameWords(title), Reverse: photo}
	}
	coins := []mintShopCoin{
		coin("V Cº CONSEJO DE ESTADO (2026) 8 REALES", 10, "consejo"),
		coin("CAMPEONES DEL MUNDIAL FIFA 2026", 5, "campeones"),
		coin("V CENT. ALVARO DE BAZAN (2026) 4 REALES", 5, "bazan"),
		coin("AÑO GAUDÍ - CASA MILÁ 8 REALES", 10, "mila"),
	}
	release := func(title string, value float64) CoinRelease {
		return CoinRelease{Country: "ES", Title: title, FaceValue: value, From: "2026-06", ImageURL: "numista"}
	}
	got := []string{}
	for _, r := range withFNMTPhotos([]CoinRelease{release("Council of State", 10), release("2026 FIFA World Cup - Spain champion", 5),
		release("Council of State", 5), release("Gaudí Centenary - Casa Milà", 10)}, coins, func(int) (NumistaTypeFacts, bool) { return NumistaTypeFacts{}, false }) {
		got = append(got, r.ImageURL)
	}
	if strings.Join(got, ",") != "consejo,campeones,numista,mila" {
		t.Errorf("photos = %v", got)
	}
	if coins[0].Words[0] != "consejo" || len(coins[0].Words) != 2 {
		t.Errorf("the shop's coins changed: %v", coins[0].Words)
	}
}

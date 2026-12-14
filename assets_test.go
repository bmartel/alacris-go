package alacris

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// vendoredHashes pins the exact bytes of the alacris runtime published as
// @alacris/core and @alacris/ui at RuntimeVersion and UIVersion.
//
// The point is not integrity — the module is what it is — but drift. A
// vendored copy of someone else's build silently goes stale; a failure here
// means `go run ./internal/vendorjs` needs running and RuntimeVersion needs
// bumping, which is exactly the moment to check the changelog.
var vendoredHashes = map[string]string{
	"alacris.dev.js":                        "11bc5a531fcbafd4f3e7b1e369b266bf6919c9a92d08c9988f2df73d4ce0bf4f",
	"alacris.js":                            "1aa83337dc5949d53d573c35a7a6da052f409e6b144c9967b085ed7bc4a4b55f",
	"context.js":                            "42245dde21109f113fabe765c1067576a5051c719232c616e67ab2fa5059cb3e",
	"signal.js":                             "9d93753aafcadd51affd88a7316ace98b3f035f9a89ebf9183bfc644043ccc8e",
	"store.js":                              "b74cd6da44392cf09a6a8ff21ff1d604bc0df4175b62f739aa7a1b9c597e5f5f",
	"ui/components/base.js":                 "35fb088e96d2f93a7110921af64979858f684c882df4536b545dd8ae2d807218",
	"ui/components/ui-accordion-item.js":    "aec6dc3c3d059ba4690c0bcd6fee7d357ea68d6d58f2b29252cb4b1bf7d894fc",
	"ui/components/ui-accordion.js":         "030b507720c34e5b10e65a86983834af938b9d92e5e834c22926b4f98399e634",
	"ui/components/ui-alert.js":             "a8448d2a672e929cb9503eaaa5844afd02ee9f6f49fe66642a6e9a2c827ad1fd",
	"ui/components/ui-app-bar.js":           "bf80e4f0582ec85c6e87a9bf10a8d253af2bcfd8239b67fc9af37511c81261fa",
	"ui/components/ui-autocomplete.js":      "1d11ae80114cc0ae008faed246da502b8dd4accea28caa180d4fe40522c35b6d",
	"ui/components/ui-avatar.js":            "32847d2873fd3ebdb9b1f1c840b379e9144b6309e476b2d789970db380576d77",
	"ui/components/ui-backdrop.js":          "1472d85b227953b2f8b1131fca02a83345b5f4782113a654093b4036692ce9d4",
	"ui/components/ui-badge.js":             "64af359e63e7b5620b6b759710569afb1f0f7b3aea331e149c6eb88f6bf179b1",
	"ui/components/ui-bottom-app-bar.js":    "48f42a267d77a33c5f120ca1178c3835d9d434a2925694bd7b0f081ca1046b96",
	"ui/components/ui-bottom-nav.js":        "6bf30a4b7894fb5d773ddab2e82892bb3453480153cc15a131266b3780742ef2",
	"ui/components/ui-breadcrumbs.js":       "b740053092944aa20429321cec3e10b84fafecb0875794763819d39a72c37bcc",
	"ui/components/ui-button-group.js":      "c2c15e490a7eb1fa6b1e9f092d0546d4c3d51a0b072b8c2a0264c040e987c018",
	"ui/components/ui-button.js":            "e07ef2ca01f56f4cfc95e6973ccdb90d089b8628d6032e00502e39260ef79c82",
	"ui/components/ui-card.js":              "3d2b56437e1779d53dbfce012f7d66ae3b381d7a1ac211b1f638282b7e36ad1b",
	"ui/components/ui-carousel-item.js":     "60853e87b599777b3dc03318ded8ca86324a7d5f76f8d084ca8b7b847ff7b609",
	"ui/components/ui-carousel.js":          "4a12471d07960721606ef4a27df76234b582a60ebdc4ab49446fc76a41c46e13",
	"ui/components/ui-chat-composer.js":     "ca27e01d1d9fd32bf29b782dbaa041e8b763d3f485c4189cbfc51d6e6503d2fd",
	"ui/components/ui-checkbox.js":          "65e57fbc396428945ce66ed58f610e4511370ced1da1e27aa45ce4b87b33af88",
	"ui/components/ui-chip-field.js":        "02d058aee2cf5ae499bf3c8e68a5d24124a6737bccb7d119f44959667a591534",
	"ui/components/ui-chip-set.js":          "94bfbcd5dd361589ce8a7868117586092b439a1c868289ea8d67a8d169aa3ab8",
	"ui/components/ui-chip.js":              "1ce9b3c9318ba5ece7ec0c033381a0bab9faab69b6cc0b4dc698658f383b73ee",
	"ui/components/ui-container.js":         "3be7cee7479ab1b9c5a0f6979ce6fcbb6399b836d8032324f7b7a31b8414cef3",
	"ui/components/ui-date-picker.js":       "7ca3e6e44b523f6a07077c7cbc5f6f58299e9b713ec1d9db3a12a45e6e516056",
	"ui/components/ui-dialog.js":            "f916e68dc0c36a7105d43e6e9d33fa53ba89855faca38b39e281e2b1cd7cd46c",
	"ui/components/ui-divider.js":           "c52f23831cd47da018bfaf4e1268af14266bbf2f149cc655ba78f136539e1022",
	"ui/components/ui-drawer.js":            "c8c9c057aa44521ec71383eb0f140876893e1ab59a1cc96024f41cb27546384b",
	"ui/components/ui-fab-menu.js":          "aea824ad27239ec8356d4244d8bfc3330ec0db4e0b82d4f61baec316db776045",
	"ui/components/ui-fab.js":               "a764472101db2a355f0825b878bd626f3e9346aba990f8faf5b83499f58146d0",
	"ui/components/ui-icon-button.js":       "275178059e599ccbf0d37fde026416fcc9300f1b4d403b127ad57e038c8db835",
	"ui/components/ui-icon.js":              "aac25f11a016050f253beb61c251737e160b72c42bf1f6fae1239665844246f3",
	"ui/components/ui-list-item.js":         "bcf889d2a92960d52ca2be5aa79c4e8f5f9e8616b43b354a9831fec74f64a5a5",
	"ui/components/ui-list.js":              "d7bb4fab1a45bb2e4ed7c28fc8b8e19e39829aea69b5d9513d61901742901b76",
	"ui/components/ui-loading-indicator.js": "28b4a5f5fed5644f9c570bacd467a75e59817670c455092a058d405c07740a6b",
	"ui/components/ui-menu-item.js":         "a5ef7378cc055c3098468cafbc6c954d3e658a3c6cfa6625c43cd696c47e4a0f",
	"ui/components/ui-menu.js":              "67e1270acc355e9a75dff92bf49bceb8cdb7a1afb0545781083e33416f8e12f7",
	"ui/components/ui-nav-item.js":          "1aeb61dcf0f88f283cd62a11f14a8f9ca666d307241540dc0b0e73dd2f6fc90c",
	"ui/components/ui-nav-rail.js":          "57dd3b75726dd3c608d2273958ed1bcdf98939910852f7e74f4fe433b1312740",
	"ui/components/ui-option.js":            "d017efbfc3a401ae25394375ac327a60cfec499c2463122f57c7906e35e7259b",
	"ui/components/ui-pagination.js":        "ce1ff348001185f0a531cd85f6958e432a67a1f4bd7b28ce10b3a76adc801512",
	"ui/components/ui-progress.js":          "3e74bad2818a99dc175bc2987c934ce59f51c388a95da46b7f7cd934bb959f3d",
	"ui/components/ui-radio-group.js":       "f19da2645da85f6a9337907f0d0945665b4b009ef112c17f7e0c1cb70c72ed37",
	"ui/components/ui-radio.js":             "10e702aa67d10c422ed659165d46a83ca161871bfc8e461a45790be6959cdf35",
	"ui/components/ui-rating.js":            "bc25cf5c6e7d12c6e0411ab16e36d1a8ca841e727bf1bcbd222d6c7dd86af984",
	"ui/components/ui-search.js":            "5bf8d6d7a50429649956af40e110735139b32139bb9b40d7ef57dbd62be982c6",
	"ui/components/ui-select.js":            "4b196c9b12e8a84745baa10bbebc1e7b0f76a028492d7efe2815a61016277e5b",
	"ui/components/ui-sheet.js":             "a9a974456e1c89e3cb6947fcce5cf568ab6d1a501fb4154699a63304addb5055",
	"ui/components/ui-side-sheet.js":        "8f0aef7d57cee42d247b4836c6a66c298c00d22a78ae604cc68275a8974a2bbd",
	"ui/components/ui-skeleton.js":          "735ffb81b95bc3810fc52b90dab1a78db34ad0506e4ee1dd5c640435d1458e11",
	"ui/components/ui-slider.js":            "58d1e166563b3786dc1ea04bc4d719e20687b8de3ff88015651034da0edca884",
	"ui/components/ui-snackbar.js":          "573125a20fb1e2a7b901b47fd326ba4b77ffc3e4140ea42339609ed219360b97",
	"ui/components/ui-spinner.js":           "45e0fe35b969f95d973629d7e9105f014410bfc7576aff77eefc728f4ba15a78",
	"ui/components/ui-split-button.js":      "585cb833613d7640003943d42ab8b224b4c2e9c4264e47ea8aad0c74e09aee24",
	"ui/components/ui-stack.js":             "368aa33a5756207f104525925244f2ed0ac55ed3ed5a81ab0fb424285cd933d6",
	"ui/components/ui-step.js":              "24a40f1183b1b97ac6e8ee7e71cdbd5a8d7d148473c19907b4fbff0c02a79f3c",
	"ui/components/ui-stepper.js":           "4c89b272d1befa189d71ca56b8a32c038e0307dcc1b04b19f1915b404a6be452",
	"ui/components/ui-surface.js":           "a2c68b9f4fe9da95f02356dac7a51e738dc77eb0e04788c905a52b6a41d32106",
	"ui/components/ui-swipe-row.js":         "cde67c394b1223470e02bacb109a0fa2cc6efcaf585cb9b9b5011ded941533b2",
	"ui/components/ui-switch.js":            "f63c4ba401451c35d1341e1d8120f4cb30fc6253c03b730c90fb6f0ed6424c45",
	"ui/components/ui-tab-panel.js":         "f9806de8d5ebccdaddc9ad91a7a662b1f3631a82462391dcb4e6a64f4ca91951",
	"ui/components/ui-tab.js":               "f8afd87bebfa5e6e0c286c765907d9515f75f46139b8d3ff74608086e15da0ee",
	"ui/components/ui-table-footer.js":      "6afcc867e269202f1051dec77b4ae53d81f905d362fdbcf37a0056f87ecdcc6c",
	"ui/components/ui-table-toolbar.js":     "d471ed2d3c4bd1718492403a575c82a63b54fe422bace401221966d883d6125f",
	"ui/components/ui-table.js":             "300188ec33bb2f7cb6d82f9e311d536b057b2e12eea93ba1fb515ec072ac748b",
	"ui/components/ui-tabs.js":              "7519a89c878f1cf60ac8090c2d3fad20da936823ca4697ce7ef568c94f307d66",
	"ui/components/ui-text-field.js":        "9359f13f1841641e3d334f3edbb9a2a73c8ca8cf650d1921851500973cf03ea6",
	"ui/components/ui-text.js":              "307bd7f81c6d7af3b8e82f5b82f2e5c45b60f13f7b453a214c712203f6b4d148",
	"ui/components/ui-time-picker.js":       "9eda362b47787da0a9ec045a449ff762b071d1183f641c1e95ee197040de29dd",
	"ui/components/ui-toggle-button.js":     "ce8a16c8e90584cfba161bdd7450e6189a2863e0fe97e3417c7b815483cf2a12",
	"ui/components/ui-toggle-group.js":      "ca8360474d7aabbc38a151ffc9a6fa70739f99a7b768d6432088cd20a176f0af",
	"ui/components/ui-toolbar.js":           "f2a3d95df7a9aba59f8918238a178839b8387cd363c0457c3a2da699b0260095",
	"ui/components/ui-tooltip.js":           "6474e276581b22a94dfa55439026be05b07261e209b156b72168e9a5d2ac21ba",
	"ui/index.js":                           "8472a3e70ee431225fc50b4ec4c597eb0fc1e0a198f5fdb8a3a2e3db2646c792",
	"ui/motion/animate.js":                  "fdba67a645bf65bd88c5aa813e58c0ac28606e86a1c49f9ea67c19d4479a51eb",
	"ui/motion/flip.js":                     "a7a31a5996d2753eb3b40d943d8a5e9bda5f27d4d4c0d4500c32b91984a4951a",
	"ui/motion/gesture.js":                  "74d52f0ebafa509eba839d6fbcc2b1ba3e318801ba1f071b4f7976109a1db532",
	"ui/motion/index.js":                    "cfafe5d5ddf925e51833003db391f1ad52e586fbc4f653de2c9afeb89883995f",
	"ui/motion/presence.js":                 "8543a02778b488c65ee044ff1c63b734c8ab3b60f1fc5621a5ccbad2af43e516",
	"ui/motion/ripple.js":                   "755137114ac45cc7648a4020d48cb636421babc325736e5186d3c0f1c2922421",
	"ui/theme/apply-theme.js":               "b82490a73b2f68166b653dfe482c8f1bd7556fda911077d8b1f263d4742ab21e",
	"ui/theme/create-theme.js":              "43aaed97298d45bace1b64dc090a9d4e7ccbb7aa8d53a395311b6ed36b8f0208",
	"ui/theme/index.js":                     "3850868ed1ccd9529acbebaf66bc383acb9f5d14d1bf5e878078b1f3944b4971",
	"ui/tokens/color.js":                    "0e4b756cabfd0eb65d6177d719fb6d15befb79dddc853a401288365a1781c49f",
	"ui/tokens/index.js":                    "9889fdd6d611540a6f63b44e1589c49e53f1b66936525ab4e117e7d114a3e555",
	"ui/tokens/sys.js":                      "e66431d53be939be7f4c3672e8145c6635ff8b5e313ff86d3cdac08702333a9f",
	"ui/tokens/system.js":                   "0cfdbe8b0ca1e1db859663242740654bb9eb473736c645f84423b9892959a005",
	"ui/tokens/typography.js":               "a9a356069c2444fadf53638b9ae0036a77e09b81ccaebf0ea087384619e73325",
	"ui/util/dir.js":                        "03993c003f828caf8518900d9d0ae556ec196c2c45aad8bb46525ec5fb0cee21",
	"ui/util/focus.js":                      "6229cb4a9d50ecdca3247715ea25b2c31d67d37b91a924c97f45492fb761437f",
	"ui/util/form.js":                       "4be83494d5bc1338dd0483bd0d541e1fa438bd7a6b38cb4464759fd01e191e70",
	"ui/util/icons.js":                      "2eb92a4336a7fc5b467df0c303e459e815056a55511716a9571154a34d66e722",
	"ui/util/keys.js":                       "97d62ddbca7e4e428e65a4d04136f320a0c3d932838f7505367df4c12e3fbfa2",
	"ui/util/popup.js":                      "fe1e8537fa980578245914a805f895f37363bdf15c0610d5ebccb8d9dc9d4b31",
	"ui/util/position.js":                   "44c6aaa93824c8ab93c5599fa9ba91a3eb3cc31e7c6af83c8cfc3864e9de0855",
	"ui/util/table.js":                      "56f6c4ea5ee99729064953f0fd524cc7640cd1299ecb974e111a4a86de3566ae",
	"ui/util/viewport.js":                   "4777a837419cd14a42574177e8d022da495d2cb30e5b161a30764b34307d9b14",
}

func TestVendoredAssets(t *testing.T) {
	assets := Assets()
	seen := map[string]bool{}
	err := fs.WalkDir(assets, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(name, ".js") {
			return nil
		}
		seen[name] = true
		want, ok := vendoredHashes[name]
		if !ok {
			t.Errorf("%s: present in assets/ but not in vendoredHashes; run: go run ./internal/vendorjs", name)
			return nil
		}
		body, err := fs.ReadFile(assets, name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return nil
		}
		sum := sha256.Sum256(body)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("%s: hash %s, want %s\n\trun: go run ./internal/vendorjs", name, got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range vendoredHashes {
		if !seen[name] {
			t.Errorf("%s: hashed but missing from assets/", name)
		}
	}

	for _, lic := range []string{"LICENSE.alacris", "LICENSE.alacris-ui"} {
		if _, err := fs.ReadFile(assets, lic); err != nil {
			t.Errorf("the vendored packages must ship their licenses: %s: %v", lic, err)
		}
	}
}

func TestRuntimeHandler(t *testing.T) {
	h := RuntimeHandler()

	t.Run("serves by file name at any mount point", func(t *testing.T) {
		for _, path := range []string{"/_alacris/alacris.js", "/static/js/alacris.js", "/alacris.js"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status %d", path, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
				t.Errorf("GET %s: content type %q", path, ct)
			}
			if !strings.Contains(rec.Body.String(), "customElements") {
				t.Errorf("GET %s: body does not look like the runtime", path)
			}
		}
	})

	t.Run("revalidates with an etag", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_alacris/store.js", nil))
		etag := rec.Header().Get("ETag")
		if etag == "" {
			t.Fatal("no ETag")
		}

		req := httptest.NewRequest(http.MethodGet, "/_alacris/store.js", nil)
		req.Header.Set("If-None-Match", etag)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotModified {
			t.Errorf("status %d, want 304", rec.Code)
		}
		if rec.Body.Len() != 0 {
			t.Errorf("304 carried a body")
		}
	})

	t.Run("serves nested UI modules", func(t *testing.T) {
		h := RuntimeHandler()
		for _, path := range []string{
			"/_alacris/ui/index.js",
			"/static/ui/index.js",
			"/_alacris/ui/theme/index.js",
		} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Errorf("GET %s: status %d", path, rec.Code)
			}
		}
		// Two different index.js files must not collapse to basename.
		idx := httptest.NewRecorder()
		h.ServeHTTP(idx, httptest.NewRequest(http.MethodGet, "/_alacris/ui/index.js", nil))
		theme := httptest.NewRecorder()
		h.ServeHTTP(theme, httptest.NewRequest(http.MethodGet, "/_alacris/ui/theme/index.js", nil))
		if idx.Body.String() == theme.Body.String() {
			t.Error("ui/index.js and ui/theme/index.js served the same bytes")
		}
	})

	t.Run("refuses anything not vendored", func(t *testing.T) {
		for _, path := range []string{"/_alacris/../../etc/passwd", "/_alacris/nope.js", "/_alacris/index.html"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusNotFound {
				t.Errorf("GET %s: status %d, want 404", path, rec.Code)
			}
		}
	})

	t.Run("rejects writes", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/_alacris/alacris.js", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("status %d, want 405", rec.Code)
		}
	})
}

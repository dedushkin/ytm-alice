package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestMixTable(t *testing.T) {
	keys, ids := map[string]bool{}, map[string]bool{}
	for _, m := range mixes {
		if keys[m.Key] || m.Title == "" || m.Group == "" || (m.id == "") == (len(m.editorial) == 0) {
			t.Fatalf("bad mix %+v", m)
		}
		keys[m.Key] = true
		if m.id != "" {
			if ids[m.id] || !playlistID.MatchString(m.id) || len(m.id) != len(mixPrefix)+33 {
				t.Fatalf("bad mix id %+v", m)
			}
			ids[m.id] = true
		}
	}
	if len(ids) != 4+7+7*4+1 {
		t.Fatalf("personal mixes: %d", len(ids))
	}
}

func TestMixVoicePhrases(t *testing.T) {
	for phrase, want := range map[string]string{
		"Алиса, включи мой супермикс":            "supermix",
		"включи супер микс":                      "supermix",
		"включи мой микс":                        "supermix",
		"включи мой микс 2":                      "my-2",
		"включи мой второй микс на ютубе":        "my-2",
		"включи романтический микс":              "romance",
		"включи романтик микс":                   "romance",
		"включи романтический микс 2":            "romance-2",
		"поставь второй романтический микс":      "romance-2",
		"включи романтический супермикс":         "romance",
		"включи микс для вечеринки один":         "party-1",
		"включи микс грустных песен":             "sad",
		"включи грустный микс":                   "sad",
		"включи микс для отдыха 03":              "chill-3",
		"включи микс для хорошего настроения":    "feelgood",
		"включи микс для тренировки, пожалуйста": "workout",
		"включи супермикс для концентрации":      "focus",
		"включи микс новых релизов":              "new",
		"включи риплей микс":                     "replay",
		"включи на ютубе романтическую музыку":   "romance",
		"включи грустную музыку на ютубе":        "sad",
		"включи на ютубе музыку для сна":         "genre-sleep",
		"включи на ютубе джаз":                   "genre-jazz",
		"включи рок музыку на ютубе":             "genre-rock",
		"включи на ютубе музыку в дорогу":        "genre-commute",
		"включи романтическую музыку":            "", // Alice and Yandex Music
		"включи джаз":                            "",
		"включи музыку":                          "",
		"включи на ютубе романтика":              "", // a song title
		"включи на ютубе металлика":              "",
		"включи на ютубе популярную музыку":      "",
		"включи микс баста":                      "",
		"включи романтический микс 5":            "",
		"включи музыку на ютубе":                 "",
		"включи миксер":                          "",
		"включи свет для вечеринки":              "",
	} {
		action, query, _ := voiceAction(phrase)
		if action != "mix" {
			query = ""
		}
		if query != want {
			t.Errorf("%q: got %q (%s), want %q", phrase, query, action, want)
		}
	}
	if a, _, _ := voiceAction("включи музыку на ютубе"); a != "recommendations" {
		t.Fatalf("recommendations phrase became %q", a)
	}
	if a, q, _ := voiceAction("включи на ютубе металлика"); a != "play" || q != "металлика" {
		t.Fatalf("artist search became %q %q", a, q)
	}
}

func musicRow(id, title string) map[string]any {
	column := func(s, video string) map[string]any {
		run := map[string]any{"text": s}
		if video != "" {
			run["navigationEndpoint"] = map[string]any{"watchEndpoint": map[string]any{"videoId": video}}
		}
		return map[string]any{"musicResponsiveListItemFlexColumnRenderer": map[string]any{"text": map[string]any{"runs": []any{run}}}}
	}
	return map[string]any{"musicResponsiveListItemRenderer": map[string]any{"playlistItemData": map[string]any{"videoId": id}, "flexColumns": []any{column(title, id), column("Artist", "")}}}
}

func musicPage(loggedIn string, rows ...any) map[string]any {
	return map[string]any{
		"responseContext": map[string]any{"serviceTrackingParams": []any{map[string]any{"service": "GFEEDBACK", "params": []any{map[string]any{"key": "logged_in", "value": loggedIn}}}}},
		"contents":        map[string]any{"musicPlaylistShelfRenderer": map[string]any{"contents": rows}},
	}
}

// mixCatalog answers like Music for the cookie SAPISID=valid and like TV
// otherwise; another cookie gets the anonymous mix with HTTP 200.
func mixCatalog(t *testing.T, id string, calls *[]string) *Catalog {
	t.Setenv("YTM_ALICE_DATA", t.TempDir())
	c := newCatalog()
	c.http = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		cookie := r.Header.Get("Cookie")
		if r.URL.Path == "/o/oauth2/token" {
			return tvReply(200, `{"access_token":"access-fixture","expires_in":3600}`), nil
		}
		*calls = append(*calls, r.URL.Host+strings.TrimPrefix(r.URL.Path, "/youtubei/v1"))
		switch (*calls)[len(*calls)-1] {
		case "music.youtube.com/browse":
			if cookie == "" {
				t.Fatal("personal mix requested from Music without cookies")
			}
			if cookie != "SAPISID=valid" {
				return jsonReply(musicPage("0", musicRow("anonymous01", "Anonymous"))), nil
			}
			return jsonReply(musicPage("1", musicRow("audioonly01", "No Video"), musicRow("audioonly02", "Second"))), nil
		case "www.youtube.com/next":
			return jsonReply(map[string]any{"queue": []any{tvTile("tvtrack0001", id, "First", "Artist", "3:00"), tvTile("tvtrack0002", id, "First (Official Video)", "Artist", "3:10"), tvTile("unrelated01", "", "Other", "Artist", "3:00")}}), nil
		case "www.youtube.com/browse":
			return jsonReply(tvPlaylistPage([]any{tvTile("tvtrack0002", id, "First (Official Video)", "Artist", "3:10"), tvTile("tvtrack0003", id, "Third", "Artist", "3:00")}, "")), nil
		}
		t.Fatalf("unexpected request %s", r.URL)
		return nil, nil
	})}
	c.auth = tvOnly()
	c.auth.AuthUser = "0"
	return c
}

func ids(tracks []Track) string {
	list := []string{}
	for _, t := range tracks {
		list = append(list, t.ID)
	}
	return strings.Join(list, " ")
}

func TestMixUsesCookiesAndFallsBackToTV(t *testing.T) {
	romance, _ := findMix("romance-2")
	ctx := context.Background()
	for _, test := range []struct {
		name, cookie, want string
		expired, more      bool
		first              string
	}{
		{"cookies", "SAPISID=valid", "audioonly01 audioonly02", false, false, "music.youtube.com/browse"},
		{"stale cookies", "SAPISID=stale", "tvtrack0001", true, true, "music.youtube.com/browse"},
		{"tv only", "", "tvtrack0001", false, true, "www.youtube.com/next"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls []string
			c := mixCatalog(t, romance.id, &calls)
			c.auth.Cookie = test.cookie
			tracks, more, err := c.mix(ctx, romance)
			if err != nil || ids(tracks) != test.want || (more != nil) != test.more || calls[0] != test.first {
				t.Fatalf("tracks=%q more=%v err=%v calls=%v", ids(tracks), more != nil, err, calls)
			}
			status := c.authStatus()
			if status.CookiesExpired != test.expired || status.Expired {
				t.Fatalf("status %+v", status)
			}
			if more != nil && ids(more(ctx)) != "tvtrack0002 tvtrack0003" {
				t.Fatal("rest of the mix")
			}
			// Fresh cookies clear the warning by themselves.
			c.auth.Cookie = "SAPISID=valid"
			if c.authStatus().CookiesExpired {
				t.Fatal("new cookies reported as expired")
			}
		})
	}
}

func TestTVRecommendationsPlayTheSupermix(t *testing.T) {
	supermix, _ := findMix("supermix")
	var calls []string
	c := mixCatalog(t, supermix.id, &calls)
	tracks, err := c.tvRecommendations(context.Background())
	if err != nil || ids(tracks) != "tvtrack0001" {
		t.Fatalf("%v %v", ids(tracks), err)
	}
}

func TestExtendQueueKeepsAReplacedQueue(t *testing.T) {
	t.Setenv("YTM_ALICE_DATA", t.TempDir())
	s := &Server{catalog: newCatalog()}
	more := func(context.Context) []Track {
		return []Track{{ID: "a", Title: "A", Artists: "X"}, {ID: "b", Title: "B", Artists: "X"}}
	}
	s.mu.Lock()
	s.installQueueLocked([]Track{{ID: "a", Title: "A", Artists: "X"}}, 0)
	serial := s.queueSerial
	s.mu.Unlock()
	s.extendQueue(context.Background(), serial, more)
	if ids(s.state.Queue) != "a b" {
		t.Fatalf("queue %q", ids(s.state.Queue))
	}
	s.mu.Lock()
	s.installQueueLocked([]Track{{ID: "c", Title: "C", Artists: "X"}}, 0)
	s.mu.Unlock()
	s.extendQueue(context.Background(), serial, more)
	if ids(s.state.Queue) != "c" {
		t.Fatalf("a slow mix changed another queue: %q", ids(s.state.Queue))
	}
}

func TestGenrePlaysAnEditorialPlaylistWithoutTheAccount(t *testing.T) {
	var none []string
	c := mixCatalog(t, "", &none)
	calls := []string{}
	c.http = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" || r.URL.Host != "music.youtube.com" {
			t.Fatal("public playlist requested with the account")
		}
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), "VL"+editorialPrefix) {
			t.Fatalf("request %s", raw)
		}
		calls = append(calls, string(raw))
		if len(calls) == 1 { // a removed playlist is replaced by another one
			return jsonReply(musicPage("0")), nil
		}
		return jsonReply(musicPage("0", musicRow("jazztrack01", "Jazz"))), nil
	})}
	jazz, _ := findMix("genre-jazz")
	tracks, more, err := c.mix(context.Background(), jazz)
	if err != nil || more != nil || ids(tracks) != "jazztrack01" || len(calls) != 2 || calls[0] == calls[1] {
		t.Fatalf("%q %v calls=%d", ids(tracks), err, len(calls))
	}
}

func TestArtistMixVoice(t *testing.T) {
	for phrase, want := range map[string][2]string{
		"включи микс my chemical romance на ютубе":  {"mix", "микс my chemical romance"},
		"Включи на youtube mix my chemical romance": {"mix", "mix my chemical romance"},
		"включи на ютубе linkin park микс":          {"mix", "linkin park микс"},
		"включи на ютубе микс":                      {"mix", "supermix"},
		"включи романтический микс на ютубе":        {"mix", "romance"},
		"включи микс linkin park":                   {"", ""}, // Alice
		"включи на ютубе my chemical romance":       {"play", "my chemical romance"},
		"включи на ютубе альбом little mix glory":   {"play", "альбом little mix glory"},
	} {
		if a, q, _ := voiceAction(phrase); a != want[0] || q != want[1] {
			t.Errorf("%q: %q %q", phrase, a, q)
		}
	}
	if name, _ := mixName("микс группы кино"); name != "кино" {
		t.Fatal(name)
	}
}

func TestArtistNameSimilarity(t *testing.T) {
	for _, p := range [][2]string{{"металлика", "Metallica"}, {"май кемикал романс", "My Chemical Romance"}, {"колдплей", "Coldplay"}, {"линкин парк", "Linkin Park"}} {
		if s := nameSimilarity(p[0], p[1]); s <= 0.6 {
			t.Errorf("%v %.2f", p, s)
		}
	}
	for _, p := range [][2]string{{"баста", "Ноггано"}, {"дабстеп", "Skrillex"}, {"my chemical romance", "Gerard Way"}} {
		if s := nameSimilarity(p[0], p[1]); s > 0.6 {
			t.Errorf("%v %.2f", p, s)
		}
	}
}

func TestArtistMix(t *testing.T) {
	artist := func(name, id string) any {
		return map[string]any{"musicResponsiveListItemRenderer": map[string]any{
			"navigationEndpoint": map[string]any{"browseEndpoint": map[string]any{"browseId": id}},
			"flexColumns":        []any{map[string]any{"musicResponsiveListItemFlexColumnRenderer": map[string]any{"text": map[string]any{"runs": []any{map[string]any{"text": name}}}}}},
		}}
	}
	for _, test := range []struct{ name, query, empty, want, cookie string }{
		{"exact name, not the top result", "микс баста", "", "UCbasta", "SAPISID=valid"},
		{"empty page, then the top result", "микс баста", "UCbasta", "UCnoggano", ""},
		{"stale cookies", "микс баста", "", "UCbasta", "SAPISID=stale"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var none []string
			c := mixCatalog(t, "", &none)
			c.auth.Cookie = test.cookie
			nextCookies := []string{}
			c.http = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				raw, _ := io.ReadAll(r.Body)
				cookie := r.Header.Get("Cookie")
				if cookie != "" && !strings.HasSuffix(r.URL.Path, "/next") {
					t.Fatal("public page requested with cookies")
				}
				switch {
				case strings.HasSuffix(r.URL.Path, "/search"):
					return jsonReply(map[string]any{"items": []any{artist("Ноггано", "UCnoggano"), artist("Баста", "UCbasta"), artist("Баста", "UCnamesake"), artist("Basta", "UCother")}}), nil
				case strings.HasSuffix(r.URL.Path, "/browse"):
					id := "UCnoggano"
					if strings.Contains(string(raw), "UCbasta") {
						id = "UCbasta"
					}
					header := map[string]any{}
					if id != test.empty {
						header["startRadioButton"] = map[string]any{"buttonRenderer": map[string]any{"navigationEndpoint": map[string]any{"watchEndpoint": map[string]any{"playlistId": "RDEM" + id}}}}
					}
					return jsonReply(map[string]any{"header": map[string]any{"musicImmersiveHeaderRenderer": header}}), nil
				case strings.HasSuffix(r.URL.Path, "/next"):
					nextCookies = append(nextCookies, cookie)
					if !strings.Contains(string(raw), "RDEM"+test.want) {
						t.Fatalf("wrong mix: %s", raw)
					}
					if cookie == "SAPISID=stale" {
						return &http.Response{StatusCode: 401, Body: io.NopCloser(strings.NewReader("{}")), Header: make(http.Header)}, nil
					}
					return jsonReply(musicPage("1", musicRow("bastasong01", "Song"))), nil
				}
				t.Fatalf("unexpected %s", r.URL)
				return nil, nil
			})}
			tracks, err := c.namedMix(context.Background(), test.query)
			if err != nil || ids(tracks) != "bastasong01" || nextCookies[0] != test.cookie {
				t.Fatalf("%q %v %v", ids(tracks), err, nextCookies)
			}
			if status := c.authStatus(); status.Expired || status.CookiesExpired != (test.cookie == "SAPISID=stale") {
				t.Fatalf("status %+v", status)
			}
		})
	}
}

func TestRadioPanelJoinsVideoAndAudioOfASong(t *testing.T) {
	item := func(id, title, byline string) any {
		runs := []any{}
		for i, part := range strings.Split(byline, " • ") {
			if i > 0 {
				runs = append(runs, map[string]any{"text": " • "})
			}
			runs = append(runs, map[string]any{"text": part})
		}
		return map[string]any{"playlistPanelVideoRenderer": map[string]any{"videoId": id, "title": map[string]any{"runs": []any{map[string]any{"text": title}}}, "longBylineText": map[string]any{"runs": runs}, "lengthText": map[string]any{"runs": []any{map[string]any{"text": "3:00"}}}}}
	}
	tracks := radioPanel(map[string]any{"contents": []any{
		item("teenagersv1", "Teenagers", "My Chemical Romance • 209 млн просмотров"),
		item("teenagersa1", "Teenagers", "My Chemical Romance • The Black Parade • 2006"),
		item("ignorance01", "Ignorance", "Paramore • Brand New Eyes • 2009"),
	}})
	if len(tracks) != 2 || tracks[0].Artists != "My Chemical Romance" || tracks[1].Artists != "Paramore" {
		t.Fatalf("%+v", tracks)
	}
}

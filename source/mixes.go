package main

import (
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// Mix is one YouTube Music mix offered in the panel and by voice.
type Mix struct {
	Key   string `json:"key"`
	Group string `json:"group"`
	Title string `json:"title"`
	// Personal mixes have a fixed playlist ID, the same for every account; the
	// signed-in session decides the contents.
	id string
	// Other entries play one of these public editorial playlists.
	editorial []string
}

const (
	mixTracks       = 100 // as many as the first page of music.youtube.com
	mixPrefix       = "RDTMAK5uy_"
	editorialPrefix = "RDCLAK5uy_"
)

var mixes = buildMixes()

func buildMixes() []Mix {
	list := []Mix{
		{Key: "supermix", Group: "Для вас", Title: "Мой супермикс", id: "kset8DisdE7LSD4TNjEVvrKRTmG7a56sY"},
		{Key: "discover", Group: "Для вас", Title: "Открытия", id: "n_5IN6hzAOwdCnM8D8rzrs3vDl12UcZpA"},
		{Key: "new", Group: "Для вас", Title: "Новые релизы", id: "lr0LWzGrq6FU9GIxWvFHTRPQD2LHMqlFA"},
		{Key: "replay", Group: "Для вас", Title: "Риплей", id: "nilrsVWxrKskY0ZUpVZ3zpB0u4LwWTVJ4"},
	}
	for i, id := range []string{"nGQKSMIkpr4o9VI_2i56pkGliD6FQRo50", "lz2owBgwWf1mjzyn_NbxzMViQzIg8IAIg", "k5UUl0lmrrfrjMpsT0CoMpdcBz1ruAO1k", "nTsa0Irmcu2li2-qHBoZxtrpG9HuC3k_Q", "lfZhS7zmIcmUhsKtkWylKzc0EN0LW90-s", "k78ni6Y4fyyl0r2eiKkBEICh9Q5wJdfXk", "lfhhWWw9v71CPrR7MRMHgZzbH6Vku9iJc"} {
		n := strconv.Itoa(i + 1)
		list = append(list, Mix{Key: "my-" + n, Group: "Для вас", Title: "Мой микс " + n, id: id})
	}
	// Supermix first, then mixes 1–3, as on the mood buttons of the Music home.
	for _, mood := range []struct {
		key, group string
		ids        []string
	}{
		{"romance", "Романтика", []string{"lk350Ugi2s9N7ZEJ3hM1SkVl2D3keV9es", "kbX1l1-3OemtrM0sfO47qvWu8ujZgmoME", "m02jfjzSiuRrxzER-L2qKuQy0p1Xvfoo0", "nS2OboBFgr75Cp3HV4CBa81fyU_qcofGk"}},
		{"sad", "Грусть", []string{"mZvWCHQ-KwmUM_ZMeZNRF93nKrLafqFp0", "k4uFyoja3DMxPFUJ9H0hbmWCDn-GlEoZQ", "mJFERvgkNhr-W0QA6RpKdgX4t2QiCca8U", "nUxNnI_Sq9nwrocdgHNgOzlPGDBBx6WD4"}},
		{"party", "Вечеринка", []string{"mdbDcSKYPmWNbqQqaWdaoHAPED-lfd9sc", "nXjjuQX63BUd9FyBHRLOAfTrT80PTZ7BM", "l8paC1ufIhYXiQXwSSrd6C98D6THK19SQ", "nK0LjwbBiKZBi3CLIY_u7xoIC32NstMVs"}},
		{"energy", "Бодрость", []string{"kskEGBYLWbdi3Z9IdjDoDEI8hEBvHEreM", "n96nZcpT9htclmgyDCXVSL4aCNv262aCE", "moBoT_VVdgxH0hIqhcSGzGMOIDqKt-g34", "nds5jAEr-hOaxVjDyC4e3a4Y1iIXJTdtw"}},
		{"chill", "Отдых", []string{"nzfwl2UYv7htL7wDoxbX8Pp6UAFBd92cQ", "nefnu_8Gan5cu88bXI8YTlTZ0gpP_yfG0", "kddCK20Aa8IItro4abs9ettQq6bE6kRMM", "k4EXFD03ox0jMzIP4NNPhl2wbxA1Wa9OM"}},
		{"feelgood", "Хорошее настроение", []string{"nuKPeaybq-IRcrMnaR-5TIfvKxB7fVJu0", "nVzZtFDuDKDO2ELZyTCZf1OMh84Vk_XzE", "mLNfS4uZnz1qlePLjmh_-0OSfcgzP6IK4", "nuDuH553aT_mFWDszaQv-p4KULACCaxGY"}},
		{"workout", "Тренировка", []string{"lYASLyO2RK1XMAg1Och0EWW1biH_JFTNk", "mVNeBBFwty5UdrYVbVfr9rb8E2KJYKkFE", "naif6fUD-mNJwBpkUTWLbLHMyXwls4YZ8", "lh3udzULRQNzLy0UWXPMJ0zvFeg1MNUxk"}},
		{"focus", "Концентрация", []string{"l3TXw3uC_sIHl4m6RMGqCyKKd2D2_pv28"}},
	} {
		for i, id := range mood.ids {
			mix := Mix{Key: mood.key, Group: mood.group, Title: "Супермикс", id: id}
			if i > 0 {
				mix.Key += "-" + strconv.Itoa(i)
				mix.Title = "Микс " + strconv.Itoa(i)
			}
			list = append(list, mix)
		}
	}
	for i := range list {
		list[i].id = mixPrefix + list[i].id
	}
	// The category pages of Music weigh up to 12 MB, too much for a speaker, so
	// their editorial playlists are listed here.
	for _, g := range []struct {
		key, title string
		ids        []string
	}{
		{"sleep", "Для сна", []string{"k83Q0BJ_yGLX2nTNKxOXb3BP3Pb7uMIN0", "lbcexX19-ShfMgzXpxayVFh_9l4Dml-kg", "lWpivTL71XRxOpopcMR26TK35Swhkgl7A", "kgpCGgJj2cEqRIaeMfGEYDHVr-m5wHQlM"}},
		{"commute", "В дороге", []string{"muSr5invJTS52u5SQSx35KszesmY-YMWQ", "l5vsK_hF93SboJt2sqZ94fLp-aE8aO9Tw", "kY7Uomg8uSGAGuvMIKc3HsVg_ipocKTrE", "k4sXYMRc7kePx3BjjVv5z2fB1CePqvVDw"}},
		{"pop", "Поп", []string{"npj3EI5VV_uv_GdeeNgVpsGe5n_9YwzoI", "nmS3YoxSwVVQk9lEQJ0UX4ZCjXsW_psU8", "nSq67AJ2d75MFNJ3j_4ClEtSgC-opBM84", "mVJ3RRi_YBfUJnZnQxLAedQQcXHujbUcg"}},
		{"rock", "Рок", []string{"k5vcGRXixxemtzK1eKDS7BeHys7mvYOdk", "nZiG9ehz_MQoWQxY5yElsLHCcG0tv9PRg", "km8O-Ih1wUwDSDLdsobHb0PURoU136_5Q", "nCM1qVE5wxDwTsQFaLSReFt1fNEeHdvNE"}},
		{"indie", "Инди", []string{"kuEc3lB_I49bqnoy24kbjutvsiOi9ZQe0", "m0Nsi5Jnn_g6qbvc7fywPRhEv1qN0PcMM", "m9Rw_g5eCJtMhuRgP1eqU3H-XW7UL6uWQ", "nh3v6aejB2HjZPMJa7uuCMfyIKyH2K-kw"}},
		{"metal", "Метал", []string{"k59GXAlPBRGnPK4iQupnDUUI1AIz1t6QM", "mk6AmqcHgCRhyJuYsQz5CCVdCF4SRGivs", "kpZGpQ4o9SiF_z92TelIuOeHLmMB-6ODI", "leGeXSJUXcic_9YyekWAjAbnSQB9hxDbg"}},
		{"hiphop", "Хип-хоп", []string{"mK9RSAOLuO3PT_u74S1YJzlUneNOgTUTE", "lYPvoz4gPFnKMw_BFojpMk7xRSIqVBkEE", "lBGRuQnsG37Akr1CY4SxL0VWFbPrbO4gs", "myzznSrnHv4d3VAWYEFRkjuSvgiAXZshk"}},
		{"rnb", "R&B и соул", []string{"nxZ3Bp0gO6_Wkb3bp9jESFoOz6bANXw4s", "mX4JK0m7lhZ8Egv1E7bbXox_e0k6rGejo", "ne3DJMol0EVIfwcuZnx2hQak0q6EbeBlY", "k0oJ5JQqsSSQQvYS8xzcAh29CFryqs0mc"}},
		{"dance", "Электроника", []string{"kLwgLlrxA4-_EchctXgTyHR4rwRaRv1wk", "kLWIr9gv1XLlPbaDS965-Db4TrBoUTxQ8", "nE25QmHW2mSEyfGan1RwORJyb0MzZqOpI", "mkXiaMATud8GJQ3aX7f0nCeCqvehA9wTQ"}},
		{"jazz", "Джаз", []string{"m7EF_vYZXBhXNuduyXmhT00DYapc8cobs", "nm4NA8cldZNPqj1D0ayZxfySeY89qedRs", "neriXH6JbZPr7Pf4LOi5bGQP-_lWRZXs4", "l3Iir9QZmCUPLjUqyR9PmYIKkkY7YEJZA"}},
		{"blues", "Блюз", []string{"m-qCrzwr92eguM1Hqshp9oBI1Uf4u7SxE", "nvvEIEyr2YI_jkmaPrhk_ci0ZG6J8V4eI", "kyynJJB9cOtVL1q2qcMR3te9qBWuHuEcs", "kdYeOg2PuX1pYE0n0sZwrDe0wQacapJ9g"}},
		{"classical", "Классика", []string{"mv1P2oVguxLCIDXavV-jcDG1lQyukfSpo", "n9hGvSNdO2TpX8jJuiThvnfrfIi1qNRnY", "kmK1aMjb7sJ6eWV95Co02JwJJmdi0z05M", "mCXhWGz-gsaTHRXqbJ3SavV9rGzZ-tUtE"}},
		{"folk", "Фолк и акустика", []string{"kNt1WT5NSpZ4HErcqC6sDbZlPTpsZW9aM", "nwv9WTWpCNUphjwSIg0sQLlPqGZQ7pfnA", "mkPdnadBmgXk28mbGxm_5uGeKvHrec208", "liwwwIG8z4P25AWeLZ2Nvydx1GwbvndEI"}},
	} {
		mix := Mix{Key: "genre-" + g.key, Group: "Жанры и плейлисты", Title: g.title}
		for _, id := range g.ids {
			mix.editorial = append(mix.editorial, editorialPrefix+id)
		}
		list = append(list, mix)
	}
	return list
}

func findMix(key string) (Mix, bool) {
	i := slices.IndexFunc(mixes, func(m Mix) bool { return m.Key == key })
	if i < 0 {
		return Mix{}, false
	}
	return mixes[i], true
}

// mixVoice recognises a mix in a spoken request. Every word has to be known:
// «включи микс баста» stays a search. Without «микс» or «ютуб» in the phrase
// the request belongs to Alice and Yandex Music.
func mixVoice(q string) (string, bool) {
	verb, rest, _ := strings.Cut(q, " ")
	if !slices.Contains([]string{"включи", "поставь", "запусти", "сыграй", "хочу"}, verb) {
		return "", false
	}
	youtube := mentionsYouTube(rest)
	if youtube {
		rest = withoutYouTube(rest)
	}
	mood, genre := "", ""
	number, mix, super, music, known := 0, false, false, false, true
	words := strings.Fields(rest)
	for _, w := range words {
		switch {
		case strings.HasPrefix(w, "супермикс") || w == "supermix":
			mix, super = true, true
		case w == "супер" || w == "super":
			super = true
		case strings.HasPrefix(w, "микс") || w == "mix":
			mix = true
		case strings.HasPrefix(w, "музык") || w == "песни" || w == "песен":
			music = true
		case slices.Contains([]string{"мой", "мои", "мне", "для", "плейлист", "номер", "под", "в", "с", "и", "меня", "вас"}, w):
		default:
			if n := spokenNumber(w); n > 0 && number == 0 {
				number = n
			} else if key := stemKey(w, moodStems); key != "" && (mood == "" || mood == key) {
				mood = key
			} else if key := stemKey(w, genreStems); key != "" && (genre == "" || genre == key) {
				genre = key
			} else {
				known = false
			}
		}
	}
	if !known || !mix && !youtube {
		return "", false
	}
	key := ""
	switch {
	case mood != "" && genre != "":
		return "", false
	case genre != "":
		if number > 0 || super {
			return "", false
		}
		key = "genre-" + genre
	case mood != "":
		// «включи на ютубе романтика» may well be a song title.
		if !mix && !music && mood != "new" && !strings.Contains(" "+rest, " для ") {
			return "", false
		}
		key = mood
		if number > 0 {
			key += "-" + strconv.Itoa(number)
		}
	case !mix:
		return "", false
	case number > 0 && !super:
		key = "my-" + strconv.Itoa(number)
	case number == 0 && (super || slices.Contains(words, "мой") || youtube && len(words) == 1):
		key = "supermix"
	}
	_, ok := findMix(key)
	return key, ok
}

// A stem matches word beginnings; «=» asks for the whole word, so that
// «металлика», «популярное» or «индийскую» are not genres.
func stemKey(word string, stems [][2]string) string {
	for _, s := range stems {
		if exact, ok := strings.CutPrefix(s[0], "="); ok && word == exact || !ok && strings.HasPrefix(word, s[0]) {
			return s[1]
		}
	}
	return ""
}

var moodStems = [][2]string{
	{"романти", "romance"}, {"любовн", "romance"}, {"romantic", "romance"}, {"romance", "romance"},
	{"груст", "sad"}, {"печал", "sad"}, {"=sad", "sad"},
	{"вечерин", "party"}, {"тусов", "party"}, {"party", "party"},
	{"бодр", "energy"}, {"энерг", "energy"}, {"energy", "energy"},
	{"отдых", "chill"}, {"расслаб", "chill"}, {"релакс", "chill"}, {"спокойн", "chill"}, {"=чил", "chill"}, {"=чилл", "chill"}, {"chill", "chill"},
	{"хорош", "feelgood"}, {"настроени", "feelgood"}, {"позитив", "feelgood"}, {"весел", "feelgood"}, {"весёл", "feelgood"},
	{"трениров", "workout"}, {"фитнес", "workout"}, {"спорт", "workout"}, {"workout", "workout"},
	{"концентрац", "focus"}, {"фокус", "focus"}, {"работы", "focus"}, {"учёбы", "focus"}, {"учебы", "focus"}, {"focus", "focus"},
	{"новинк", "new"}, {"новинок", "new"}, {"новых", "new"}, {"новые", "new"}, {"релиз", "new"},
	{"риплей", "replay"}, {"реплей", "replay"}, {"replay", "replay"},
	{"открыти", "discover"}, {"дискавер", "discover"}, {"discover", "discover"},
}

var genreStems = [][2]string{
	{"сна", "sleep"}, {"засыпани", "sleep"}, {"=дороги", "commute"}, {"=дороге", "commute"}, {"=дорогу", "commute"}, {"=поп", "pop"}, {"поп-музык", "pop"}, {"=рок", "rock"}, {"рок-музык", "rock"}, {"=инди", "indie"}, {"=метал", "metal"}, {"=металл", "metal"},
	{"хип-хоп", "hiphop"}, {"хипхоп", "hiphop"}, {"=рэп", "hiphop"}, {"соул", "rnb"}, {"электрон", "dance"}, {"танцевальн", "dance"},
	{"джаз", "jazz"}, {"блюз", "blues"}, {"классик", "classical"}, {"классическ", "classical"}, {"фолк", "folk"}, {"акустическ", "folk"},
}

func spokenNumber(w string) int {
	for i, forms := range []string{"1 01 один первый", "2 02 два второй", "3 03 три третий", "4 04 четыре четвертый четвёртый", "5 05 пять пятый", "6 06 шесть шестой", "7 07 семь седьмой"} {
		if slices.Contains(strings.Fields(forms), w) {
			return i + 1
		}
	}
	return 0
}

// mix returns the tracks to start with and, for a TV sign-in, a loader of the
// rest: its playlist pages hold 15 tracks each, too slow before the first song.
func (c *Catalog) mix(ctx context.Context, m Mix) (tracks []Track, more func(context.Context) []Track, err error) {
	if len(m.editorial) > 0 {
		tracks, err = c.editorialTracks(ctx, m.editorial)
		return newRadioTracks(nil, tracks), nil, err
	}
	auth := c.credentials()
	if auth == nil {
		return nil, nil, errNoAccount
	}
	// Only the Music web client lists the whole mix; TV omits the songs without
	// a video. A TV sign-in may carry browser cookies for it.
	if session := auth.cookieSession(); session != nil {
		tracks, err = c.browseTracks(ctx, session, "VL"+m.id, mixTracks)
		if err == nil && len(tracks) > 0 {
			c.setCookiesExpired(session.Cookie, false)
			return newRadioTracks(nil, tracks), nil, nil
		}
		if errors.Is(err, errSessionExpired) {
			c.setCookiesExpired(session.Cookie, true)
		}
		if !auth.isTV() {
			if err == nil {
				err = errNoTracks
			}
			return nil, nil, err
		}
		log.Print("mix: cookies did not work, using the TV sign-in")
	}
	data, err := c.requestWithAuth(ctx, "next", map[string]any{"playlistId": m.id}, auth)
	if err != nil {
		return nil, nil, err
	}
	// The watch queue lists a song twice, as the audio track and as its video.
	tracks = newRadioTracks(nil, parseTileQueue(data, m.id))
	if len(tracks) == 0 {
		return nil, nil, errNoTracks
	}
	return tracks, func(ctx context.Context) []Track {
		rest, err := c.browseTracks(ctx, auth, "VL"+m.id, mixTracks)
		if err != nil {
			log.Print("mix: the rest is not loaded: " + logSafe(err.Error()))
		}
		return rest
	}, nil
}

// browseTracks reads playlist pages until limit; a late failure keeps the
// tracks already read.
func (c *Catalog) browseTracks(ctx context.Context, auth *Credentials, id string, limit int) ([]Track, error) {
	epoch := c.authEpoch.Load()
	tracks, seen, tokens := []Track{}, map[string]bool{}, map[string]bool{}
	body := map[string]any{"browseId": id}
	for {
		page, err := c.requestWithAuth(ctx, "browse", body, auth)
		if err == nil && auth != nil && signedOut(page) {
			err = errSessionExpired
		}
		if err == nil && c.authEpoch.Load() != epoch {
			return nil, errors.New("аккаунт изменился; повторите загрузку")
		}
		if err != nil {
			return tracks, err
		}
		content := browseContents(page)
		for _, track := range parseTracks(content) {
			if !seen[track.ID] && len(tracks) < limit {
				seen[track.ID] = true
				tracks = append(tracks, track)
			}
		}
		token := continuationToken(content)
		if token == "" || tokens[token] || len(tracks) >= limit {
			return tracks, nil
		}
		tokens[token] = true
		body = map[string]any{"continuation": token}
	}
}

// signedOut: with dead cookies Music answers 200 with somebody's anonymous mix.
func signedOut(page any) bool {
	services, _ := get(page, "responseContext", "serviceTrackingParams").([]any)
	for _, service := range services {
		params, _ := get(service, "params").([]any)
		for _, p := range params {
			if str(get(p, "key")) == "logged_in" {
				return str(get(p, "value")) == "0"
			}
		}
	}
	return false
}

func (c *Catalog) setCookiesExpired(cookie string, expired bool) {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	if expired {
		c.staleCookie = cookie
	} else {
		c.staleCookie = ""
	}
}

// editorialTracks plays a random playlist and tries another one if it is gone.
// The playlists are public and are requested without the account.
func (c *Catalog) editorialTracks(ctx context.Context, playlists []string) ([]Track, error) {
	err := errNoTracks
	for _, i := range rand.Perm(len(playlists))[:min(2, len(playlists))] {
		tracks, e := c.browseTracks(ctx, nil, "VL"+playlists[i], mixTracks)
		if len(tracks) > 0 {
			return tracks, nil
		}
		if e != nil {
			err = e
		}
	}
	return nil, err
}

// mixName returns the name in «микс linkin park» or «linkin park микс», and
// whether «микс» came first; the name is empty for any other request.
func mixName(q string) (name string, first bool) {
	words := strings.Fields(strings.ToLower(q))
	isMix := func(w string) bool { return w == "микс" || w == "mix" }
	if len(words) < 2 {
		return "", false
	}
	if isMix(words[0]) {
		words = words[1:]
		for len(words) > 1 && slices.Contains([]string{"группы", "артиста", "исполнителя", "певца", "певицы", "песен", "из", "по"}, words[0]) {
			words = words[1:]
		}
		return strings.Join(words, " "), true
	}
	if isMix(words[len(words)-1]) {
		return strings.Join(words[:len(words)-1], " "), false
	}
	return "", false
}

// namedMix plays the artist's own mix. A video search for «микс linkin park»
// finds hour-long compilations by strangers. «Микс дабстеп» is no artist and
// plays a playlist; «blinding lights mix» may be a song and is searched.
func (c *Catalog) namedMix(ctx context.Context, q string) ([]Track, error) {
	name, first := mixName(q)
	if name == "" {
		name, first = strings.TrimSpace(q), true
	}
	if stemKey(name, otherGenres) != "" { // artists called «Dubstep» exist too
		return c.lookup(ctx, "плейлист "+name)
	}
	tracks, err := c.artistMix(ctx, name)
	if err == nil {
		return tracks, nil
	}
	if !errors.Is(err, errNoTracks) {
		return nil, err
	}
	if first {
		return c.lookup(ctx, "плейлист "+name)
	}
	return c.playLookup(ctx, q)
}

// artistMix starts the radio of the artist's page: 50 songs by the artist and
// similar ones.
func (c *Catalog) artistMix(ctx context.Context, name string) ([]Track, error) {
	page, err := c.requestWithAuth(ctx, "search", map[string]any{"query": name, "params": "EgWKAQIgAWoKEAkQChAFEAMQBA=="}, nil)
	if err != nil {
		return nil, err
	}
	for _, id := range artistCandidates(name, page) {
		page, err := c.requestWithAuth(ctx, "browse", map[string]any{"browseId": id}, nil)
		if err != nil {
			return nil, err
		}
		header := get(page, "header", "musicImmersiveHeaderRenderer")
		if header == nil {
			header = get(page, "header", "musicVisualHeaderRenderer")
		}
		watch := get(header, "startRadioButton", "buttonRenderer", "navigationEndpoint", "watchEndpoint")
		if watch == nil { // little-known artists have only their own songs
			watch = get(header, "playButton", "buttonRenderer", "navigationEndpoint", "watchEndpoint")
		}
		if str(get(watch, "playlistId")) == "" {
			continue // an empty page
		}
		body := map[string]any{"isAudioOnly": true}
		for _, key := range []string{"videoId", "playlistId", "params"} {
			if value := str(get(watch, key)); value != "" {
				body[key] = value
			}
		}
		return c.artistRadio(ctx, body)
	}
	return nil, errNoTracks
}

// artistRadio asks with the browser cookies, if there are any, so that YouTube
// may consider the listener's taste. The radio is public and plays without them.
func (c *Catalog) artistRadio(ctx context.Context, body map[string]any) ([]Track, error) {
	if auth := c.credentials(); auth != nil {
		if session := auth.cookieSession(); session != nil {
			page, err := c.requestWithAuth(ctx, "next", body, session)
			if errors.Is(err, errSessionExpired) || err == nil && signedOut(page) {
				c.setCookiesExpired(session.Cookie, true)
			}
			if tracks := radioPanel(page); err == nil && len(tracks) > 0 {
				return tracks, nil
			}
		}
	}
	page, err := c.requestWithAuth(ctx, "next", body, nil)
	if err != nil {
		return nil, err
	}
	tracks := radioPanel(page)
	if len(tracks) == 0 {
		return nil, errNoTracks
	}
	return tracks, nil
}

// radioPanel reads the watch queue. Its byline is «artist • album • year» or
// «artist • views», and it lists the video and the audio track of one song.
func radioPanel(page any) []Track {
	tracks := parseTracks(page)
	for i := range tracks {
		tracks[i].Artists, _, _ = strings.Cut(tracks[i].Artists, " • ")
	}
	return newRadioTracks(nil, tracks)
}

// Genres without a button: they play a playlist, not an artist of that name.
var otherGenres = [][2]string{
	{"дабстеп", "g"}, {"dubstep", "g"}, {"=техно", "g"}, {"=techno", "g"}, {"=хаус", "g"}, {"=house", "g"}, {"=транс", "g"}, {"=trance", "g"},
	{"=фонк", "g"}, {"=phonk", "g"}, {"=лоуфай", "g"}, {"=lo-fi", "g"}, {"=lofi", "g"}, {"драм-н-бейс", "g"}, {"драм н бейс", "g"}, {"drum and bass", "g"},
	{"синтвейв", "g"}, {"synthwave", "g"}, {"=эмбиент", "g"}, {"=ambient", "g"}, {"=панк", "g"}, {"=панк-рок", "g"}, {"=регги", "g"}, {"=reggae", "g"}, {"=кантри", "g"}, {"=country", "g"}, {"=диско", "g"}, {"=шансон", "g"}, {"k-pop", "g"},
}

// artistCandidates returns up to three artist pages to try. The page with the
// exact name may be empty: the songs of «Баста» are on the page «Ноггано»,
// which YouTube puts first. Then come similar spellings: «металлика» is Metallica.
func artistCandidates(name string, page any) []string {
	var exact, similar []string
	top, best := "", 0.6
	walkMaps(page, func(m map[string]any) {
		item, ok := m["musicResponsiveListItemRenderer"]
		if !ok {
			return
		}
		id := str(get(item, "navigationEndpoint", "browseEndpoint", "browseId"))
		columns, _ := get(item, "flexColumns").([]any)
		if !strings.HasPrefix(id, "UC") || len(columns) == 0 {
			return
		}
		if top == "" {
			top = id
		}
		title := text(get(columns[0], "musicResponsiveListItemFlexColumnRenderer", "text"))
		if normalize(title) == normalize(name) {
			exact = append(exact, id)
		} else if score := nameSimilarity(name, title); score > best {
			similar, best = []string{id}, score
		}
	})
	if len(exact) > 0 {
		// Not the second exact match: it is a namesake.
		exact = []string{exact[0], top}
	}
	list := []string{}
	for _, id := range append(exact, similar...) {
		if !slices.Contains(list, id) && len(list) < 3 {
			list = append(list, id)
		}
	}
	return list
}

// nameSimilarity is 1 for equal names; Cyrillic spelling is compared by sound.
func nameSimilarity(a, b string) float64 {
	x, y := []rune(strings.Join(searchWords(a), "")), []rune(strings.Join(searchWords(b), ""))
	if len(x) == 0 || len(y) == 0 {
		return 0
	}
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i := range x {
		diagonal := row[0]
		row[0] = i + 1
		for j := range y {
			cost := diagonal
			if x[i] != y[j] {
				cost = min(diagonal, row[j], row[j+1]) + 1
			}
			diagonal, row[j+1] = row[j+1], cost
		}
	}
	return 1 - float64(row[len(y)])/float64(max(len(x), len(y)))
}

func walkMaps(x any, visit func(map[string]any)) {
	switch v := x.(type) {
	case map[string]any:
		visit(v)
		for _, key := range sortedKeys(v) {
			walkMaps(v[key], visit)
		}
	case []any:
		for _, item := range v {
			walkMaps(item, visit)
		}
	}
}

// extendQueue appends the rest of a mix unless another queue replaced it.
func (s *Server) extendQueue(ctx context.Context, serial uint64, more func(context.Context) []Track) {
	rest := more(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.queueSerial != serial || s.closing || s.queueCast {
		return
	}
	added := newRadioTracks(s.state.Queue, rest)
	s.queueOrder = append(s.queueOrder, added...)
	if s.settingsLocked().Shuffle {
		rand.Shuffle(len(added), func(i, j int) { added[i], added[j] = added[j], added[i] })
	}
	s.state.Queue = append(s.state.Queue, added...)
	s.saveLocked()
}

package alerts

import (
	"context"
	"regexp"
	"slices"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

func canadian() *Sender {
	return &Sender{
		Lang: func(context.Context) string { return "fr-CA" },
		Lines: func(string) *Phrases {
			return NewPhrases(map[string]string{
				"Added {name}":                      "from the pack",
				"no seeders for {n} hours":          "aucun partageur depuis {n} heures",
				"it was turned down":                "il a été refusé",
				"Downloader {name} does not answer": "Le téléchargeur {name} ne répond pas",
			})
		},
		TitleText: func(_ context.Context, _, tmdb, _ string) (string, string) {
			if tmdb == "1" {
				return "Au cœur de la bête", "Un synopsis."
			}
			return "", ""
		},
		EpisodeNames: func(context.Context, string, int, string) map[int]string {
			return map[int]string{1: "Le début", 2: "Épisode 2"}
		},
	}
}

func event(moment, kind, text string, data map[string]any) Message {
	return Message{Moment: moment, lang: "fr-CA", Text: text, Event: &domain.Event{Kind: kind, Data: data},
		Subject: say("fr-CA", moment) + ": Heart of the Beast (2026)", Movie: &Movie{Name: "Heart of the Beast", TMDB: "1"}}
}

func TestInLanguageLibraryMoments(t *testing.T) {
	s := canadian()
	for _, c := range []struct {
		m             Message
		subject, text string
	}{
		{event(MomentAdd, domain.EventTitleAdded, "Added Heart of the Beast", nil),
			"Ajouté : Au cœur de la bête (2026)", "Ajouté : Au cœur de la bête"},
		{event(MomentGrab, "download_sent", "Sent The.Road to X.mkv to qBittorrent", map[string]any{"release": "The.Road to X.mkv", "downloader": "qBittorrent"}),
			"Envoyé au téléchargement : Au cœur de la bête (2026)", "The.Road to X.mkv envoyé à qBittorrent"},
		{event(MomentRename, domain.EventRenamed, "Renamed The Road to X.mkv to La route.mkv", map[string]any{"from": "a/The Road to X.mkv", "to": "a/La route.mkv"}),
			"Renommé : Au cœur de la bête (2026)", "Ancien nom : The Road to X.mkv\nNouveau nom : La route.mkv"},
		{event(MomentDownloadFailed, "download_failed", "Download failed: no seeders for 6 hours\nrelease: A.B\ndownloader: qB", nil),
			"Échec du téléchargement : Au cœur de la bête (2026)", "Le téléchargement a échoué : aucun partageur depuis 6 heures\nFichier : A.B\nTéléchargeur : qB"},
		{event(MomentImport, "import_done", "Import done: 1 placed by hardlink\nquality: 720p → 1080p\nsize: 1.5 GB → 700 MB", nil),
			"Dans la bibliothèque : Au cœur de la bête (2026)", "1 fichier importé (lien physique)\nQualité : 720p → 1080p\nTaille : 1,5 Go → 700 Mo"},
		{event(MomentDecision, domain.EventNeedsDecision, "Needs a decision: Heart of the Beast\nreason: words nobody knows", nil),
			"Décision à prendre : Au cœur de la bête (2026)", "Décision à prendre pour Au cœur de la bête\nRaison : words nobody knows"},
	} {
		got := s.inLanguage(context.Background(), c.m)
		if got.Subject != c.subject || got.Text != c.text {
			t.Errorf("%q:\n got %q, %q\nwant %q, %q", c.m.Text, got.Subject, got.Text, c.subject, c.text)
		}
	}
}

func TestInLanguageRequests(t *testing.T) {
	s := canadian()
	for _, c := range []struct{ en, want string }{
		{"Ana asked for Heart of the Beast (2026) in 4K. Approve or turn it down on the Requests page.", "Ana demande Au cœur de la bête (2026) en 4K. Approuvez ou refusez sur la page Demandes."},
		{"Heart of the Beast (2026), seasons 1, 2 and 3 was turned down by Leo. Note: Heart of it, sorry", "Leo a refusé la demande pour Au cœur de la bête (2026), saisons 1, 2 et 3. Note : Heart of it, sorry"},
		{"Ready to watch: Heart of the Beast (2026)", "Prêt à regarder : Au cœur de la bête (2026)"},
		{"3 new episodes of Heart of the Beast are in the Library and ready to watch.", "3 nouveaux épisodes de « Au cœur de la bête » sont dans la bibliothèque, prêts à regarder."},
		{"Ana reported a problem with Heart of the Beast (2026), Season 2: Won't play. Note: stops. Twice See it on the Reports page.", "Ana signale un problème avec Au cœur de la bête (2026), saison 2 : ne joue pas. Note : stops. Twice\nVoyez les détails sur la page des signalements."},
		{"Ready to watch: Heart of the Beasts", "Prêt à regarder : Heart of the Beasts"},
	} {
		m := s.inLanguage(context.Background(), Message{Moment: MomentReady, Text: c.en, TitleName: "Heart of the Beast", TitleKind: "movie", TitleTMDB: "1", About: "x"})
		if m.Text != c.want || m.About != "Un synopsis." {
			t.Errorf("%q:\n got %q\nwant %q", c.en, m.Text, c.want)
		}
	}
}

func TestInLanguageKeeps(t *testing.T) {
	s := canadian()
	m := event(MomentAdd, domain.EventTitleAdded, "Added Heart of the Beast", nil)
	m.ownName = true
	if got := s.inLanguage(context.Background(), m); got.Text != "Ajouté : Heart of the Beast" {
		t.Errorf("a title a person named: %q", got.Text)
	}
	for _, moment := range []string{MomentSummary, MomentPlugin} {
		if got := s.inLanguage(context.Background(), Message{Moment: moment, Text: "Added Dune"}); got.Text != "Added Dune" {
			t.Errorf("%s: %q", moment, got.Text)
		}
	}
	s.Lang = func(context.Context) string { return "" }
	if got := s.inLanguage(context.Background(), m); got.Text != m.Text || got.Subject != m.Subject {
		t.Errorf("no language picked: %+v", got)
	}
}

func TestInLanguageEpisodeNames(t *testing.T) {
	s := canadian()
	m := Message{Moment: MomentImport, lang: "fr-CA", Event: &domain.Event{Kind: "import_done"}, Subject: "x", Text: "S01E01 Pilot\nS01E02 Fire",
		Show: &Show{Name: "Show", TMDB: "7"}, Episodes: []Episode{{1, 1, "Pilot"}, {1, 2, "Fire"}}}
	if got := s.inLanguage(context.Background(), m).Text; got != m.Text {
		t.Errorf("a show numbered by another source: %q", got)
	}
	m.tmdbNumbers = true
	if got := s.inLanguage(context.Background(), m).Text; got != "S01E01 Le début\nS01E02 Fire" {
		t.Errorf("episodes: %q", got)
	}
}

// Every own line keeps the English line's gaps, so no name or number is lost.
func TestOwnPhrasesKeepGaps(t *testing.T) {
	gap := regexp.MustCompile(`\{(\w+)\}`)
	// The subject of these checks says nothing more.
	quiet := []string{"Fixed: downloads waiting for their files ", "Fixed: imported downloads waiting to be cleared ", "Fixed: backups ", "Fixed: update check ",
		"Fixed: trailer lookups ", "Fixed: config folder ", "Download "}
	for lang, p := range ownPhrases {
		for _, ph := range p.lines {
			var got []string
			for _, m := range gap.FindAllStringSubmatch(ph.said, -1) {
				got = append(got, m[1])
			}
			want := slices.Clone(ph.gaps)
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) && !slices.Contains(quiet, ph.parts[0]) {
				t.Errorf("%s: %q has gaps %v, English %v", lang, ph.said, got, want)
			}
		}
	}
}

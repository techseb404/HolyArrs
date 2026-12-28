package alerts

import (
	"sort"
	"strings"
)

// Phrases maps the English lines HolyArrs writes to one app language. A line
// may hold {gaps}: "Sent {release} to {downloader}".
type Phrases struct {
	exact map[string]string
	lines []phrase
}

// phrase is one English line cut at its gaps, with what it is said as.
type phrase struct {
	parts []string // the fixed text around the gaps, one more than gaps
	gaps  []string
	said  string
	fixed int
}

// NewPhrases reads English lines and what each is said as.
func NewPhrases(said map[string]string) *Phrases {
	p := &Phrases{exact: map[string]string{}}
	for en, to := range said {
		if en == "" || to == "" {
			continue
		}
		if ph := cutPhrase(en, to); len(ph.gaps) > 0 {
			p.lines = append(p.lines, ph)
		} else {
			p.exact[en] = to
		}
	}
	// The line with the most fixed text is the closest one, so it goes first.
	sort.Slice(p.lines, func(i, j int) bool {
		a, b := p.lines[i], p.lines[j]
		if a.fixed != b.fixed {
			return a.fixed > b.fixed
		}
		return strings.Join(a.parts, "{}") < strings.Join(b.parts, "{}")
	})
	return p
}

func cutPhrase(en, to string) phrase {
	ph := phrase{said: to}
	rest := en
	for {
		open := strings.IndexByte(rest, '{')
		end := strings.IndexByte(rest, '}')
		if open < 0 || end < open {
			break
		}
		ph.parts, ph.gaps = append(ph.parts, rest[:open]), append(ph.gaps, rest[open+1:end])
		ph.fixed += open
		rest = rest[end+1:]
	}
	ph.parts, ph.fixed = append(ph.parts, rest), ph.fixed+len(rest)
	return ph
}

// read gives what text holds in each gap, or false when it is another line.
func (ph phrase) read(text string) (map[string]string, bool) {
	rest, ok := strings.CutPrefix(text, ph.parts[0])
	if !ok {
		return nil, false
	}
	last := len(ph.gaps) - 1
	rest, ok = strings.CutSuffix(rest, ph.parts[last+1])
	if !ok {
		return nil, false
	}
	vals := make(map[string]string, len(ph.gaps))
	for i, gap := range ph.gaps {
		v := rest
		if i < last {
			if rest == "" {
				return nil, false
			}
			// A gap is never empty, so the search starts after one letter.
			at := strings.Index(rest[1:], ph.parts[i+1])
			if at < 0 {
				return nil, false
			}
			v, rest = rest[:at+1], rest[at+1+len(ph.parts[i+1]):]
		}
		if v == "" {
			return nil, false
		}
		vals[gap] = v
	}
	return vals, true
}

func (ph phrase) fill(vals map[string]string) string {
	pairs := make([]string, 0, 2*len(vals))
	for k, v := range vals {
		pairs = append(pairs, "{"+k+"}", v)
	}
	return strings.NewReplacer(pairs...).Replace(ph.said)
}

// ownPhrases are lines worded for a message, used before the language pack's
// (which are worded for a page). A language not listed uses its pack alone.
var ownPhrases = map[string]*Phrases{"fr-ca": NewPhrases(map[string]string{
	// What the Library and the Downloaders did.
	"Added {name}":                             "Ajouté : {name}",
	"New cover art":                            "Nouvelle affiche",
	"Needs a decision: {name}":                 "Décision à prendre pour {name}",
	"Sent {release} to {downloader}":           "{release} envoyé à {downloader}",
	"Download {id}: finished":                  "Le téléchargement est terminé.",
	"Download failed: {reason}":                "Le téléchargement a échoué : {reason}",
	"Import done: 1 placed":                    "1 fichier importé",
	"Import done: {n} placed":                  "{n} fichiers importés",
	"Import done: 1 placed by {how}":           "1 fichier importé ({how})",
	"Import done: {n} placed by {how}":         "{n} fichiers importés ({how})",
	"Import done: 1 placed ({which})":          "1 fichier importé ({which})",
	"Import done: {n} placed ({which})":        "{n} fichiers importés ({which})",
	"Import partly_done: 1 placed":             "Importation incomplète : 1 fichier importé",
	"Import partly_done: {n} placed":           "Importation incomplète : {n} fichiers importés",
	"Import partly_done: 1 placed ({which})":   "Importation incomplète : 1 fichier importé ({which})",
	"Import partly_done: {n} placed ({which})": "Importation incomplète : {n} fichiers importés ({which})",
	"Imported by hand: {file}":                 "Importé à la main : {file}",
	"Renamed {from} to {to}":                   "Ancien nom : {from}\nNouveau nom : {to}",
	"Deleted {name} from the Library":          "{name} n'est plus dans la bibliothèque",
	"Deleted {file} of {name}":                 "Fichier supprimé : {file} ({name})",
	"Deleted the {version} files of {name}":    "Fichiers {version} supprimés : {name}",
	"hardlink":                                 "lien physique", "copy": "copie", "move": "déplacement", "reflink": "copie légère",

	"{line}; not replaced (setting)":          "{line}; non remplacé (réglage)",
	"marked failed":                           "marqué comme échoué",
	"the Downloader says {reason}":            "message du téléchargeur : {reason}",
	"not sent: {reason}":                      "non envoyé : {reason}",
	"stuck on metadata for 1 hour":            "bloqué aux métadonnées depuis 1 heure",
	"stuck on metadata for {n} hours":         "bloqué aux métadonnées depuis {n} heures",
	"slower than {speed} KB/s for 1 hour":     "plus lent que {speed} ko/s depuis 1 heure",
	"slower than {speed} KB/s for {n} hours":  "plus lent que {speed} ko/s depuis {n} heures",
	"no progress for 1 hour":                  "aucun progrès depuis 1 heure",
	"dangerous files: {file}":                 "fichiers dangereux : {file}",
	"fake files instead of the media: {file}": "faux fichiers au lieu de la vidéo : {file}",
	"skipped: the video is packed in a RAR, ZIP or 7z archive, and the Pick rules say never packed": "ignoré : la vidéo est dans une archive RAR, ZIP ou 7z, et vos règles les refusent",
	"nothing could be placed": "aucun fichier n'a pu être placé",
	"nothing could be placed: not enough free space in the Library folder":    "aucun fichier n'a pu être placé : pas assez d'espace libre dans le dossier de la bibliothèque",
	"the files were removed by another app before HolyArrs could import them": "une autre application a retiré les fichiers avant que HolyArrs puisse les importer",
	"the download did not hold {file}":                                        "le téléchargement ne contenait pas {file}",
	"Too many parts missing on the news servers":                              "trop de parties manquantes sur les serveurs Usenet",
	"Some parts were missing on the news servers":                             "des parties manquaient sur les serveurs Usenet",
	"Damaged and could not be repaired":                                       "endommagé et impossible à réparer",
	"Unpack needs a password":                                                 "un mot de passe est demandé pour l'extraction",
	"Unpack failed":                                                           "l'extraction a échoué",
	"Stopped: the disk is full":                                               "arrêté : le disque est plein",
	"Moving the files failed":                                                 "le déplacement des fichiers a échoué",
	"A post-processing script failed":                                         "un script de traitement a échoué",
	"no progress for {n} hours":                                               "aucun progrès depuis {n} heures",
	"Download stalled: {reason}. The Downloader or its VPN may be offline. Files kept; searching again, and this Release can be picked again":                     "Téléchargement bloqué : {reason}. Le téléchargeur ou son VPN est peut-être hors ligne. Les fichiers sont gardés; une nouvelle recherche est en cours.",
	"Download stalled {n} times in a row: {reason}. The Downloader or its VPN may be offline. Files kept; this Release waits {days} days before it is sent again": "Téléchargement bloqué {n} fois de suite : {reason}. Le téléchargeur ou son VPN est peut-être hors ligne. Les fichiers sont gardés; prochain essai de ce fichier dans {days} jours.",

	// Health lines the pages say by their check, so the pack has no words for them.
	"HolyArrs {version} is out (this is {id})": "HolyArrs {version} est sorti (version actuelle : {id})",
	"The last backup failed: {reason}":         "La dernière sauvegarde a échoué : {reason}",
	"No enabled Indexer checks for new Releases, so only searches find them. Turn on RSS monitoring for at least one enabled Indexer.":                                       "Aucun indexeur actif ne surveille les nouveautés : seules les recherches les trouvent. Activez la surveillance RSS pour au moins un indexeur.",
	"No enabled Indexer is used for automatic searches, so missing titles are never searched for on their own. Turn on Automatic searches for at least one enabled Indexer.": "Aucun indexeur actif ne sert aux recherches automatiques : les titres manquants ne sont jamais cherchés tout seuls. Activez les recherches automatiques pour au moins un indexeur.",

	// Subtitles.
	"fr-ca": "français (Canada)", "fr": "français", "en": "anglais", "es": "espagnol",
	"{want} (forced)":                                            "{want} (forcés)",
	"{want} (hearing-impaired)":                                  "{want} (pour malentendants)",
	"Saved {want} subtitle from {site} (score {score})":          "Sous-titres {want} enregistrés depuis {site} (note : {score})",
	"Saved a better {want} subtitle from {site} (score {score})": "Meilleurs sous-titres {want} enregistrés depuis {site} (note : {score})",
	"A {want} subtitle from {site} could not be saved: {reason}": "Les sous-titres {want} de {site} n'ont pas pu être enregistrés : {reason}",
	"Paused Subtitle site {site} until {time} ({kind})":          "Site de sous-titres {site} en pause jusqu'au {time} ({kind})",

	// The lines under the first one.
	"reason: {reason}":         "Raison : {reason}",
	"release: {release}":       "Fichier : {release}",
	"version: {version}":       "Version : {version}",
	"downloader: {downloader}": "Téléchargeur : {downloader}",
	"save_path: {path}":        "Dossier : {path}",
	"from: {path}":             "Provenance : {path}",
	"message: {reason}":        "Message : {reason}",
	"quality: {was} → {now}":   "Qualité : {was} → {now}",
	"release: {was} → {now}":   "Fichier : {was} → {now}",
	"size: {size} → {size2}":   "Taille : {size} → {size2}",

	// A health check that passes again.
	"Fixed: Library folder {name}":                           "Réglé : dossier de la bibliothèque {name}",
	"Fixed: free space on {name}":                            "Réglé : espace libre sur {name}",
	"Fixed: free space on Config folder":                     "Réglé : espace libre du dossier de configuration",
	"Fixed: Source {name}":                                   "Réglé : source {name}",
	"Fixed: Downloader {name}":                               "Réglé : téléchargeur {name}",
	"Fixed: downloads waiting for their files {name}":        "Réglé : téléchargements en attente de leurs fichiers",
	"Fixed: Downloader save folder {name}":                   "Réglé : dossier de téléchargement de {name}",
	"Fixed: Downloader for {name}":                           "Réglé : téléchargeur pour {name}",
	"Fixed: Downloader added twice {name}":                   "Réglé : téléchargeur ajouté en double ({name})",
	"Fixed: imported downloads waiting to be cleared {name}": "Réglé : téléchargements importés à retirer du téléchargeur",
	"Fixed: backups {name}":                                  "Réglé : sauvegardes",
	"Fixed: update check {name}":                             "Réglé : recherche de mises à jour",
	"Fixed: trailer lookups {name}":                          "Réglé : recherche de bandes-annonces",
	"Fixed: people check on {name}":                          "Réglé : vérification des personnes sur {name}",
	"Fixed: import check by plugin {name}":                   "Réglé : vérification des importations par le plugiciel {name}",
	"Fixed: public address of {name}":                        "Réglé : adresse publique de {name}",
	"Fixed: config folder {name}":                            "Réglé : dossier de configuration",

	// Requests.
	"{person} asked for {label}": "{person} demande {label}",
	"{person} asked for {label}. Approve or turn it down on the Requests page.": "{person} demande {label}. Approuvez ou refusez sur la page Demandes.",
	"Approved: {label}":        "Demande approuvée : {label}",
	"Turned down: {label}":     "Demande refusée : {label}",
	"Ready to watch: {label}":  "Prêt à regarder : {label}",
	"Ready to listen: {label}": "Prêt à écouter : {label}",
	"{label} was approved. HolyArrs is looking for it; you will hear when it is ready.":                                                           "Demande approuvée pour {label}. HolyArrs s'occupe de le trouver; vous aurez un message quand ce sera prêt.",
	"{label} was approved by {person}. HolyArrs is looking for it; you will hear when it is ready.":                                               "{person} a approuvé la demande pour {label}. HolyArrs s'occupe de le trouver; vous aurez un message quand ce sera prêt.",
	"{label} was approved. HolyArrs keeps it up to date; you will hear when the episodes you asked for are ready.":                                "Demande approuvée pour {label}. HolyArrs suit la série; vous aurez un message quand les épisodes demandés seront prêts.",
	"{label} was approved by {person}. HolyArrs keeps it up to date; you will hear when the episodes you asked for are ready.":                    "{person} a approuvé la demande pour {label}. HolyArrs suit la série; vous aurez un message quand les épisodes demandés seront prêts.",
	"{label} was approved. HolyArrs keeps the albums you asked for up to date; you will hear when every track is ready to listen to.":             "Demande approuvée pour {label}. HolyArrs suit les albums demandés; vous aurez un message quand toutes les pistes seront prêtes.",
	"{label} was approved by {person}. HolyArrs keeps the albums you asked for up to date; you will hear when every track is ready to listen to.": "{person} a approuvé la demande pour {label}. HolyArrs suit les albums demandés; vous aurez un message quand toutes les pistes seront prêtes.",
	"{label} was turned down by {person}.":                                          "{person} a refusé la demande pour {label}.",
	"{label} is in the Library and ready to watch.":                                 "{label} est dans la bibliothèque, prêt à regarder.",
	"{label} is in the Library and ready to listen to.":                             "{label} est dans la bibliothèque, prêt à écouter.",
	"{label} is in the Library":                                                     "{label} est dans la bibliothèque",
	"{label} is in the Library and ready to watch. You followed it, so here it is.": "{label} est dans la bibliothèque, prêt à regarder. Vous le suiviez, alors le voici.",
	"{label} is in the Library. You will hear about its new episodes and seasons.":  "{label} est dans la bibliothèque. Vous aurez un message pour ses nouveaux épisodes et ses nouvelles saisons.",
	"A new episode of {label}":                                                      "Nouvel épisode : {label}",
	"{n} new episodes of {label}":                                                   "{n} nouveaux épisodes : {label}",
	"A new episode of {label} is in the Library and ready to watch.":                "Un nouvel épisode de « {label} » est dans la bibliothèque, prêt à regarder.",
	"{n} new episodes of {label} are in the Library and ready to watch.":            "{n} nouveaux épisodes de « {label} » sont dans la bibliothèque, prêts à regarder.",
	"A new album from {label}":                                                      "Nouvel album : {label}",
	"{n} new albums from {label}":                                                   "{n} nouveaux albums : {label}",
	"A new album from {label} is in the Library and ready to play.":                 "Un nouvel album de « {label} » est dans la bibliothèque, prêt à écouter.",
	"{n} new albums from {label} are in the Library and ready to play.":             "{n} nouveaux albums de « {label} » sont dans la bibliothèque, prêts à écouter.",

	// Problem reports.
	"{person} reported a problem: {label}":                                                          "{person} signale un problème : {label}",
	"{person} reported a problem with {label}: {problem}. See it on the Reports page.":              "{person} signale un problème avec {label} : {problem}. Voyez les détails sur la page des signalements.",
	"{person} reported a problem with {label}: {problem}. Note: {note} See it on the Reports page.": "{person} signale un problème avec {label} : {problem}. Note : {note}\nVoyez les détails sur la page des signalements.",
	"Fixed: {label}": "Réglé : {label}",
	"The problem you reported with {label} ({problem}) was fixed by {person}.":               "{person} a réglé le problème que vous aviez signalé avec {label} ({problem}).",
	"The problem you reported with {label} ({problem}) was fixed by {person}. Reply: {note}": "{person} a réglé le problème que vous aviez signalé avec {label} ({problem}). Réponse : {note}",
	"Picture": "image", "Sound": "son", "Subtitles": "sous-titres", "Won't play": "ne joue pas", "Other": "autre",

	// Send a test.
	"HolyArrs test": "Test de HolyArrs",
	"This is a test from HolyArrs. If you can read it, the Alert {name} works.": "Ceci est un test de HolyArrs. Si vous pouvez le lire, l'alerte {name} fonctionne.",
})}

// French for the lines this fork adds, until a language pack has them. Not meant for the official project: its words come from the packs.
type Words = Record<string, string>;

const fr: Words = {
	'ui.audio.label': 'Audio',
	'ui.audio.original': '{language} : langue originale',
	'ui.audio.likely': '{language} probable',
	'ui.audio.possible': '{language} possible',
	'ui.audio.none': '{language} : aucun signe',
	'ui.audio.checking': 'Vérification des copies qui existent…',
	'ui.audio.failed': 'Impossible de vérifier les copies.',
	'ui.audio.available': 'Disponible en {language} ({n})',
	'ui.audio.availableDubs': 'Disponible en {language} ({n}) :',
	'ui.audio.noCopy': 'Aucune copie en {language} trouvée',
	'ui.audio.nothing': 'Aucune copie trouvée pour l’instant',
	'ui.audio.later': 'Il pourrait en sortir une plus tard.',
	'ui.audio.dub': '{place} ({n})',
	'ui.audio.quebec': 'Québec',
	'ui.audio.others': 'Autres langues : {list}',
	'ui.audio.several': 'Plusieurs langues, non précisées : {n}',
	'ui.audio.unnamed': 'Langue non précisée : {n}',
	'discover.titleTrailers.subtitled': 'sous-titré {language}',
	'settings.naming.showTitleLanguage': 'Langue des noms pour les séries',
	'settings.naming.showTitleLanguageHint': 'Noms des séries et des épisodes dans les nouveaux dossiers et fichiers; ceux qui existent changent seulement au renommage',
	'settings.naming.showTitleLanguageSame': 'Même que la langue des noms'
};

/** words with the fork's lines for a language, where they still read in English. */
export function withForkWords(l: string, words: Words, en: Words): Words {
	if (l !== 'fr' && l !== 'fr-ca') return words;
	const own = Object.entries(fr).filter(([k]) => k in en && words[k] === en[k]);
	return { ...words, ...Object.fromEntries(own) };
}

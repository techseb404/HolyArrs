// What a movie's audio looks like in the app's language, before anyone asks for it: a guess from its details, then what the Sources hold.
import { appLocale, t } from '#lib/core/i18n/i18n.svelte.ts';

export interface AudioHint {
	language: string;
	level: 'original' | 'likely' | 'possible' | 'none';
}
export interface AudioAnswer {
	state: 'none' | 'running' | 'done' | 'failed';
	total: number;
	languages: { language: string; count: number; regions?: Record<string, number> }[];
	several: number;
	unnamed: number;
	/** Why it failed, for people who manage the Library. */
	reason?: string;
}

const LEVELS = ['original', 'likely', 'possible', 'none'];
const MAX_OTHERS = 3;

/** The hint in loose server data; undefined when there is none. */
export function audioHint(raw: unknown): AudioHint | undefined {
	const h = raw as Partial<AudioHint> | null | undefined;
	return h && typeof h.language === 'string' && LEVELS.includes(h.level ?? '') ? (h as AudioHint) : undefined;
}

const base = (lang: string) => lang.split('-')[0];

/** A language in the app's words: "French", or "French (Canada)" for a region's own dub. */
export function languageWord(code: string): string {
	try {
		return new Intl.DisplayNames([appLocale() ?? 'en'], { type: 'language', languageDisplay: 'standard' }).of(code) ?? code;
	} catch {
		return code;
	}
}

/** Where a dub is from: "Quebec" for fr-CA, else the region's name, such as "France". */
function dubPlace(code: string): string {
	if (code.toLowerCase() === 'fr-ca') return t('ui.audio.quebec');
	const region = code.split('-').at(-1) ?? code;
	try {
		return new Intl.DisplayNames([appLocale() ?? 'en'], { type: 'region' }).of(region) ?? code;
	} catch {
		return code;
	}
}

const first = (s: string) => s.charAt(0).toLocaleUpperCase(appLocale()) + s.slice(1);

/** The guess, such as "French likely". */
export function hintWord(h: AudioHint): string {
	return first(t(`ui.audio.${h.level}`, { language: languageWord(base(h.language)) }));
}

export interface AudioLines {
	/** Copies name the app's language. */
	found: boolean;
	head: string;
	/** The dubs of the app's language the copies name, one line each. */
	dubs: string[];
	rest: string[];
}

/** What the Sources hold, for someone who reads the app in `lang`. */
export function audioLines(a: AudioAnswer, lang: string): AudioLines {
	if (!a.total) return { found: false, head: t('ui.audio.nothing'), dubs: [], rest: [] };
	const want = base(lang);
	const language = languageWord(want);
	const own = a.languages.find((l) => l.language === want);
	const rest: string[] = [];
	// The reader's own region first, then the most common.
	const mine = (r: string) => Number(r.toLowerCase() === lang);
	const dubs = Object.entries(own?.regions ?? {}).sort((x, y) => mine(y[0]) - mine(x[0]) || y[1] - x[1]).map(([r, n]) => t('ui.audio.dub', { place: dubPlace(r), n }));
	const others = a.languages.filter((l) => l !== own).slice(0, MAX_OTHERS);
	if (others.length) rest.push(t('ui.audio.others', { list: others.map((l) => `${languageWord(l.language)} ${l.count}`).join(', ') }));
	if (a.several) rest.push(t('ui.audio.several', { n: a.several }));
	if (a.unnamed) rest.push(t('ui.audio.unnamed', { n: a.unnamed }));
	const head = !own ? t('ui.audio.noCopy', { language }) : dubs.length ? t('ui.audio.availableDubs', { language, n: own.count }) : t('ui.audio.available', { language, n: own.count });
	return { found: !!own, head, dubs, rest };
}

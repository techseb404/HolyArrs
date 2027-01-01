import { afterEach, describe, expect, it } from 'vitest';
import { lang } from '#lib/core/i18n/i18n.svelte.ts';
import { audioHint, audioLines, hintWord, type AudioAnswer } from './audio-words.ts';

const answer = (a: Partial<AudioAnswer>): AudioAnswer => ({ state: 'done', total: 10, languages: [], several: 0, unnamed: 0, ...a });

describe('audio words', () => {
	afterEach(() => (lang.value = 'en'));

	it('names the language of a hint in the app’s words', () => {
		expect(hintWord({ language: 'fr-ca', level: 'likely' })).toBe('French likely');
		lang.value = 'fr-ca';
		expect(hintWord({ language: 'fr-ca', level: 'likely' })).toBe('Français likely');
	});
	it('drops a hint it does not know', () => {
		expect(audioHint({ language: 'fr', level: 'sure' })).toBeUndefined();
		expect(audioHint(undefined)).toBeUndefined();
		expect(audioHint({ language: 'fr', level: 'none' })?.level).toBe('none');
	});
	it('counts the app’s language with its dubs, then the others', () => {
		const l = audioLines(answer({ languages: [{ language: 'en', count: 48 }, { language: 'fr', count: 14, regions: { 'fr-CA': 3, 'fr-FR': 8 } }], several: 5, unnamed: 2 }), 'fr-ca');
		expect(l.found).toBe(true);
		expect(l.head).toBe('Available in French (14):');
		expect(l.dubs).toStrictEqual(['Quebec (3)', 'France (8)']);
		expect(l.rest).toStrictEqual(['Other languages: English 48', 'Several languages, not named: 5', 'Language not named: 2']);
	});
	it('gives the count beside the language when no copy names a dub', () => {
		expect(audioLines(answer({ languages: [{ language: 'fr', count: 4 }] }), 'fr-ca')).toStrictEqual({ found: true, head: 'Available in French (4)', dubs: [], rest: [] });
	});
	it('says when no copy names the language, and when there is no copy at all', () => {
		expect(audioLines(answer({ languages: [{ language: 'en', count: 1 }] }), 'es-419')).toMatchObject({ found: false, head: 'No copy in Spanish found' });
		expect(audioLines(answer({ total: 0 }), 'fr')).toStrictEqual({ found: false, head: 'No copy found for now', dubs: [], rest: [] });
	});
});

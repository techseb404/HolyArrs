import { expect, it } from 'vitest';
import { withForkWords } from './fork-words.ts';

it('fills only known lines still in English, and only in French', () => {
	const en = { 'ui.audio.label': 'Audio', 'ui.audio.nothing': 'No copy', 'ui.audio.none': 'None', other: 'Other' };
	const fr = withForkWords('fr-ca', { ...en, 'ui.audio.none': 'du pack' }, en);
	expect(fr['ui.audio.nothing']).toBe('Aucune copie trouvée pour l’instant');
	expect(fr['ui.audio.none']).toBe('du pack');
	expect(Object.keys(fr)).toStrictEqual(Object.keys(en));
	expect(withForkWords('de', en, en)).toBe(en);
});

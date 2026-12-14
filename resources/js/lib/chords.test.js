import { describe, expect, it } from 'vitest';
import { diagramSvg, suggestCapo, transposeChord, transposeKey, voicing } from './chords';

describe('transposeKey', () => {
    it('prefers the conventional spelling', () => {
        expect(transposeKey('C', 1)).toBe('Db');
        expect(transposeKey('C', 6)).toBe('F#');
        expect(transposeKey('Am', 1)).toBe('Bbm');
        expect(transposeKey('Am', -3)).toBe('F#m');
        expect(transposeKey('G', 12)).toBe('G');
    });
});

describe('transposeChord', () => {
    it('keeps quality and bass note', () => {
        expect(transposeChord('Am7(b5)', 2, 'C')).toBe('Bm7(b5)');
        expect(transposeChord('D/F#', -2, 'D')).toBe('C/E');
        expect(transposeChord('Cmaj7', 3, 'C')).toBe('Ebmaj7');
    });

    it('spells by target key', () => {
        expect(transposeChord('A', 1, 'A')).toBe('Bb');
        expect(transposeChord('A', 1, 'Bb')).toBe('A#');
    });

    it('follows the original accidental without key', () => {
        expect(transposeChord('Bb', 2)).toBe('C');
        expect(transposeChord('Bb', 1)).toBe('B');
        expect(transposeChord('Eb', -1)).toBe('D');
        expect(transposeChord('Ab', 2)).toBe('Bb');
        expect(transposeChord('F#m', 1)).toBe('Gm');
    });

    it('leaves non-chords untouched', () => {
        expect(transposeChord('N.C.', 3, 'C')).toBe('N.C.');
    });

    it('キーからの文字の距離を保って #/♭ を選ぶ', () => {
        // キー Eb の曲の Eaug（Eb の半音上を E と書いている）は、F に移調すると F#aug
        expect(transposeChord('Eaug', 2, 'Eb')).toBe('F#aug');
        expect(transposeChord('Gm7b5/F', 2, 'Eb')).toBe('Am7b5/G');
        expect(transposeChord('Ab', 2, 'Eb')).toBe('Bb');
        // キー C の F#m7b5 と Bb は、D に移調しても # 系・♭ 系を保つ
        expect(transposeChord('F#m7b5', 2, 'C')).toBe('G#m7b5');
        expect(transposeChord('Bb', 2, 'C')).toBe('C');
        expect(transposeChord('Ab', 2, 'C')).toBe('Bb');
        expect(transposeChord('C#dim7', 5, 'C')).toBe('F#dim7');
    });

    it('無理な綴りになるときは移調後のキーに合わせる', () => {
        // キー Eb の B（本来は Cb）を E へ: 文字どおりだと B# になるので C
        expect(transposeChord('B', 1, 'Eb')).toBe('C');
        // キー C の F# を B へ: 文字どおりだと E# になるので F
        expect(transposeChord('F#', -1, 'C')).toBe('F');
        // キー C の Db を Db へ: 文字どおりだと Ebb になるので D
        expect(transposeChord('Db', 1, 'C')).toBe('D');
    });

    it('キーが読めなければ元の表記に従う', () => {
        expect(transposeChord('Eaug', 2, '')).toBe('F#aug');
        expect(transposeChord('Ebaug', 2, 'X')).toBe('Faug');
        expect(transposeChord('C', 0, 'C')).toBe('C');
    });
});

describe('voicing', () => {
    it('uses open shapes', () => {
        expect(voicing('C').frets).toEqual(['x', 3, 2, 0, 1, 0]);
        expect(voicing('Em').frets).toEqual([0, 2, 2, 0, 0, 0]);
        expect(voicing('Am').frets).toEqual(['x', 0, 2, 2, 1, 0]);
    });

    it('uses the lower barre shape', () => {
        expect(voicing('F').frets).toEqual([1, 3, 3, 2, 1, 1]);
        expect(voicing('Bm').frets).toEqual(['x', 2, 4, 4, 3, 2]);
        expect(voicing('C#m7').frets).toEqual(['x', 4, 6, 4, 5, 4]);
    });

    it('normalizes aliases', () => {
        expect(voicing('CM7').frets).toEqual(voicing('Cmaj7').frets);
        expect(voicing('Bm7-5').approx).toBeNull();
        expect(voicing('Bm7-5').frets).toEqual(['x', 2, 3, 2, 3, 'x']);
    });

    it('approximates unknown tensions and slash chords', () => {
        expect(voicing('G7(b9)')).toMatchObject({ approx: 'G7', frets: [3, 2, 0, 0, 0, 1] });
        expect(voicing('D/F#').approx).toBe('D');
        expect(voicing('N.C.')).toBeNull();
    });

    it('never produces negative frets', () => {
        for (const root of ['C', 'Db', 'D', 'Eb', 'E', 'F', 'Gb', 'G', 'Ab', 'A', 'Bb', 'B']) {
            for (const q of ['', 'm', '7', 'm7', 'maj7', 'sus4', '7sus4', 'm7b5', 'dim', 'aug', '6', 'm6', 'add9', '9', 'mM7']) {
                const f = voicing(root + q).frets.filter((x) => x !== 'x');
                expect(Math.min(...f), root + q).toBeGreaterThanOrEqual(0);
            }
        }
    });
});

describe('suggestCapo', () => {
    it('finds the capo for open shapes', () => {
        // Eb の曲: カポ 1 で D の形
        expect(suggestCapo(['Eb', 'Bb7', 'Ab', 'Cm'], 0, 'Eb')).toBe(1);
        // 既に簡単なら 0、バレーの F があればカポ 5 (G D Em C)
        expect(suggestCapo(['C', 'G', 'Am', 'Em'], 0, 'C')).toBe(0);
        expect(suggestCapo(['C', 'G', 'Am', 'F'], 0, 'C')).toBe(5);
    });
});

describe('diagramSvg', () => {
    const hasBarre = (name) => diagramSvg(voicing(name).frets).includes('<rect');

    it('draws a barre only when the lowest string is barred', () => {
        expect(hasBarre('F')).toBe(true);
        expect(hasBarre('Bm')).toBe(true);
        expect(hasBarre('D')).toBe(false);
        expect(hasBarre('C')).toBe(false);
        expect(hasBarre('A')).toBe(false);
    });
});

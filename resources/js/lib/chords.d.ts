export function noteIndex(letter: string, accidental?: string): number;
export function parseChord(name: string): { root: number; quality: string; bass: number | null } | null;
export function parseKey(key: string): { root: number; minor: boolean } | null;
export function transposeKey(key: string, semitones: number): string;
export function transposeChord(name: string, semitones: number, key?: string | null): string;
export function voicing(name: string): { frets: (number | 'x')[]; approx: string | null } | null;
export function diagramSvg(frets: (number | 'x')[]): string;
export function suggestCapo(chords: string[], semitones: number, key: string | null): number;

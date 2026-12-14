// コード名の移調とギターのコードダイアグラム生成。

const SHARP = ['C', 'C#', 'D', 'D#', 'E', 'F', 'F#', 'G', 'G#', 'A', 'A#', 'B'];
const FLAT = ['C', 'Db', 'D', 'Eb', 'E', 'F', 'Gb', 'G', 'Ab', 'A', 'Bb', 'B'];
const NATURAL = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 };

// ♭系で書くのが自然なキー（メジャー / マイナー）
const FLAT_KEYS = ['F', 'Bb', 'Eb', 'Ab', 'Db', 'Dm', 'Gm', 'Cm', 'Fm', 'Bbm', 'Ebm'];

const CHORD = /^([A-G])([#b♯♭]?)(.*?)(?:\/([A-G])([#b♯♭]?))?$/;

const mod12 = (n) => ((n % 12) + 12) % 12;

export function noteIndex(letter, accidental = '') {
    let n = NATURAL[letter];
    if (accidental === '#' || accidental === '♯') n += 1;
    if (accidental === 'b' || accidental === '♭') n -= 1;
    return mod12(n);
}

export function parseChord(name) {
    const m = CHORD.exec(name);
    if (!m) return null;
    return {
        root: noteIndex(m[1], m[2]),
        rootFlat: m[2] === 'b' || m[2] === '♭',
        quality: m[3],
        bass: m[4] ? noteIndex(m[4], m[5]) : null,
    };
}

export function parseKey(key) {
    const m = /^([A-G])([#b]?)(m?)$/.exec(key ?? '');
    if (!m) return null;
    return { root: noteIndex(m[1], m[2]), minor: m[3] === 'm' };
}

function spell(index, useFlat) {
    return (useFlat ? FLAT : SHARP)[mod12(index)];
}

/** キーを半音 semitones 動かしたキー名。 */
export function transposeKey(key, semitones) {
    const k = parseKey(key);
    if (!k) return key;
    const suffix = k.minor ? 'm' : '';
    const sharpName = SHARP[mod12(k.root + semitones)] + suffix;
    const flatName = FLAT[mod12(k.root + semitones)] + suffix;
    // 異名同音のうち調号が少ない方（F#/Gb は F#、Ebm/D#m は Ebm 等）を採る
    return FLAT_KEYS.includes(flatName) ? flatName : sharpName;
}

const LETTERS = ['C', 'D', 'E', 'F', 'G', 'A', 'B'];

// 調号の少ない曲ではまず使わない綴り。これになるときは素直な綴りに戻す
const AWKWARD = ['E#', 'B#', 'Fb', 'Cb'];

/**
 * キーからの「文字の距離」を保って音名を綴る。
 * 例: キー Eb で E と書かれた音を F へ移調すると、Eb→F と同じく文字を 1 つ進めて F#（Gb ではない）。
 * 書き手が選んだ #/♭（経過的な半音上げか下げか）を移調後も保つため。
 * ダブルシャープ・ダブルフラットや E# などになるときは null（呼び出し側で素直な綴りにする）。
 */
function spellByLetter(letter, pitch, letterShift) {
    const target = LETTERS[(LETTERS.indexOf(letter) + letterShift) % 7];
    const accidental = { 0: '', 1: '#', 11: 'b' }[mod12(pitch - NATURAL[target])];
    if (accidental === undefined) return null;
    const name = target + accidental;
    return AWKWARD.includes(name) ? null : name;
}

/**
 * コード名を半音 semitones 動かす。
 * key を渡すと、キーからの文字の距離を保って綴る（無理な綴りになるときは移調後のキーに合わせた #/♭）。
 * key が無ければ元のコードの表記に従う。
 * コードとして読めないもの（N.C. など）はそのまま返す。
 */
export function transposeChord(name, semitones, key = null) {
    const m = CHORD.exec(name);
    if (!m) return name;
    if (mod12(semitones) === 0) return name;

    const c = parseChord(name);
    const toKey = key && parseKey(key) ? transposeKey(key, semitones) : null;
    const useFlat = toKey ? FLAT_KEYS.includes(toKey) : c.rootFlat;
    const letterShift = toKey ? mod12(LETTERS.indexOf(toKey[0]) - LETTERS.indexOf(key[0]) + 7) % 7 : null;
    const note = (letter, pitch) =>
        (letterShift !== null && spellByLetter(letter, pitch + semitones, letterShift)) || spell(pitch + semitones, useFlat);

    let result = note(m[1], c.root) + c.quality;
    if (c.bass !== null) result += '/' + note(m[4], c.bass);
    return result;
}

// ---------------------------------------------------------------------------
// ギターのダイアグラム
// 押さえ方は 6 弦→1 弦の順。'x' はミュート、0 は開放。

const OPEN = {
    C: ['x', 3, 2, 0, 1, 0],
    C7: ['x', 3, 2, 3, 1, 0],
    Cmaj7: ['x', 3, 2, 0, 0, 0],
    Cadd9: ['x', 3, 2, 0, 3, 0],
    D: ['x', 'x', 0, 2, 3, 2],
    Dm: ['x', 'x', 0, 2, 3, 1],
    D7: ['x', 'x', 0, 2, 1, 2],
    Dm7: ['x', 'x', 0, 2, 1, 1],
    Dmaj7: ['x', 'x', 0, 2, 2, 2],
    Dsus4: ['x', 'x', 0, 2, 3, 3],
    G: [3, 2, 0, 0, 0, 3],
    G7: [3, 2, 0, 0, 0, 1],
    Gmaj7: [3, 2, 0, 0, 0, 2],
    B7: ['x', 2, 1, 2, 0, 2],
    Fmaj7: ['x', 'x', 3, 2, 1, 0],
};

// ルートを 6 弦に置く形（E フォーム）。数字はバレー位置からの相対フレット。
const E_SHAPE = {
    '': [0, 2, 2, 1, 0, 0],
    m: [0, 2, 2, 0, 0, 0],
    7: [0, 2, 0, 1, 0, 0],
    m7: [0, 2, 0, 0, 0, 0],
    maj7: [0, 'x', 1, 1, 0, 'x'],
    sus4: [0, 2, 2, 2, 0, 0],
    '7sus4': [0, 2, 0, 2, 0, 0],
};

// ルートを 5 弦に置く形（A フォーム）。
const A_SHAPE = {
    '': ['x', 0, 2, 2, 2, 0],
    m: ['x', 0, 2, 2, 1, 0],
    7: ['x', 0, 2, 0, 2, 0],
    m7: ['x', 0, 2, 0, 1, 0],
    maj7: ['x', 0, 2, 1, 2, 0],
    sus4: ['x', 0, 2, 2, 3, 0],
    '7sus4': ['x', 0, 2, 0, 3, 0],
    m7b5: ['x', 0, 1, 0, 1, 'x'],
    dim7: ['x', 0, 1, 2, 1, 2],
    aug: ['x', 0, 3, 2, 2, 1],
    6: ['x', 0, 2, 2, 2, 2],
    m6: ['x', 0, 2, 2, 1, 2],
    add9: ['x', 0, 2, 4, 2, 0],
    9: ['x', 0, -1, 0, 0, 'x'],
    mmaj7: ['x', 0, 2, 1, 1, 0],
};

// 表記ゆれを正規化する
const ALIASES = [
    [/^(M7|△7|Maj7|maj)$/, 'maj7'],
    [/^(min|-)$/, 'm'],
    [/^(m7-5|m7\(b5\)|m7\(-5\)|ø|φ)$/, 'm7b5'],
    [/^(dim|o|o7|dim7)$/, 'dim7'],
    [/^(\+|aug|\+5|\(#5\))$/, 'aug'],
    [/^sus$/, 'sus4'],
    [/^(mM7|m\(maj7\)|mMaj7)$/, 'mmaj7'],
    [/^(7\(9\)|9)$/, '9'],
    [/^(2|add2)$/, 'add9'],
];

// 載っていない和音は近いものに寄せる（「≒」付きで表示する）
const FALLBACKS = [
    [/^m.*7/, 'm7'],
    [/^(maj|M|△)/, 'maj7'],
    [/^7sus/, '7sus4'],
    [/^sus/, 'sus4'],
    [/^m/, 'm'],
    [/^(7|9|11|13)/, '7'],
    [/.*/, ''],
];

function normalizeQuality(quality) {
    for (const [re, to] of ALIASES) {
        if (re.test(quality)) return to;
    }
    return quality;
}

/**
 * コード名から押さえ方を求める。
 * @returns {{frets: (number|'x')[], approx: string|null}|null}
 */
export function voicing(name) {
    const c = parseChord(name);
    if (!c) return null;

    let quality = normalizeQuality(c.quality);
    let approx = null;

    if (!(quality in A_SHAPE) && !(quality in E_SHAPE)) {
        quality = FALLBACKS.find(([re]) => re.test(quality))[1];
        approx = SHARP[c.root] + quality;
    }
    if (c.bass !== null && approx === null) {
        approx = SHARP[c.root] + quality;
    }

    for (const spelling of [SHARP[c.root], FLAT[c.root]]) {
        const open = OPEN[spelling + quality];
        if (open) return { frets: open, approx };
    }

    const candidates = [];
    if (quality in E_SHAPE) candidates.push(place(E_SHAPE[quality], mod12(c.root - 4)));
    if (quality in A_SHAPE) candidates.push(place(A_SHAPE[quality], mod12(c.root - 9)));

    const highest = (frets) => Math.max(...frets.filter((f) => f !== 'x'));
    candidates.sort((a, b) => highest(a) - highest(b));

    return { frets: candidates[0], approx };
}

function place(shape, base) {
    const min = Math.min(...shape.filter((f) => f !== 'x'));
    if (base + min < 0) base += 12;
    return shape.map((f) => (f === 'x' ? 'x' : f + base));
}

/** ダイアグラムの SVG 文字列。 */
export function diagramSvg(frets) {
    const W = 84;
    const H = 100;
    const left = 14;
    const top = 18;
    const gap = 12; // 弦の間隔
    const fretH = 15;
    const rows = 5;

    const pressed = frets.filter((f) => f !== 'x' && f > 0);
    const maxFret = pressed.length ? Math.max(...pressed) : 0;
    const start = maxFret <= rows ? 1 : Math.min(...pressed);

    const parts = [];
    const x = (s) => left + s * gap;
    const y = (fret) => top + (fret - start + 0.5) * fretH;

    // フレット線とナット
    for (let i = 0; i <= rows; i++) {
        const w = i === 0 && start === 1 ? 3 : 1;
        parts.push(`<line x1="${x(0)}" y1="${top + i * fretH}" x2="${x(5)}" y2="${top + i * fretH}" stroke="currentColor" stroke-width="${w}"/>`);
    }
    for (let s = 0; s < 6; s++) {
        parts.push(`<line x1="${x(s)}" y1="${top}" x2="${x(s)}" y2="${top + rows * fretH}" stroke="currentColor"/>`);
    }
    if (start > 1) {
        parts.push(`<text x="${left - 4}" y="${top + fretH * 0.5 + 4}" font-size="10" text-anchor="end" fill="currentColor">${start}</text>`);
    }

    // バレー: 鳴らす最低音の弦を最低フレットで押さえ、同じフレットが 2 本以上あり、
    // そこから高音側に開放弦もミュートも無いとき（D の xx0232 などは指 3 本）
    const low = pressed.length ? Math.min(...pressed) : 0;
    const barreStrings = frets.map((f, s) => (f === low ? s : -1)).filter((s) => s >= 0);
    const lowestString = frets.findIndex((f) => f !== 'x');
    let barre = null;
    if (low > 0 && barreStrings.length >= 2 && barreStrings[0] === lowestString) {
        const from = barreStrings[0];
        const to = 5;
        if (frets.slice(from).every((f) => f !== 0 && f !== 'x')) barre = { from, to };
    }
    if (barre) {
        parts.push(`<rect x="${x(barre.from) - 4}" y="${y(low) - 4}" width="${x(barre.to) - x(barre.from) + 8}" height="8" rx="4" fill="currentColor"/>`);
    }

    frets.forEach((f, s) => {
        if (f === 'x') {
            parts.push(`<text x="${x(s)}" y="${top - 5}" font-size="10" text-anchor="middle" fill="currentColor">×</text>`);
        } else if (f === 0) {
            parts.push(`<circle cx="${x(s)}" cy="${top - 8}" r="3" fill="none" stroke="currentColor"/>`);
        } else if (!(barre && f === low)) {
            parts.push(`<circle cx="${x(s)}" cy="${y(f)}" r="4.5" fill="currentColor"/>`);
        }
    });

    return `<svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" role="img">${parts.join('')}</svg>`;
}

/** 開放弦中心で押さえやすいコード。カポ提案の判定に使う。 */
const EASY = new Set([
    'C', 'D', 'E', 'G', 'A', 'Am', 'Dm', 'Em',
    'C7', 'D7', 'E7', 'G7', 'A7', 'B7', 'Am7', 'Dm7', 'Em7',
    'Cmaj7', 'Dmaj7', 'Fmaj7', 'Gmaj7', 'Amaj7', 'Emaj7',
    'Dsus4', 'Esus4', 'Asus4', 'Cadd9',
]);

/**
 * 実音を変えずに押さえやすくなるカポ位置を返す（0〜7）。
 * 押さえやすいコードの割合が最も高いものを選び、同点なら低いカポを優先。
 */
export function suggestCapo(chords, semitones, key) {
    const names = chords.filter((c) => parseChord(c));
    if (!names.length) return 0;

    let best = { capo: 0, score: -1 };
    for (let capo = 0; capo <= 7; capo++) {
        const easy = names.filter((c) => {
            const shape = transposeChord(c, semitones - capo, key).split('/')[0];
            return EASY.has(shape);
        }).length;
        const score = easy / names.length;
        if (score > best.score + 1e-9) best = { capo, score };
    }
    return best.capo;
}

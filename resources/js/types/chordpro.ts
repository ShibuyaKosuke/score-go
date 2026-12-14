export type Segment = { bar: string } | { chord: string | null; lyric: string };

export type MeasureChord = { name: string | null; beats: number | null; accent: boolean };

export type Measure = { left: string | null; chords: MeasureChord[]; right: string | null; note: string | null };

export type Block =
    | { type: 'section'; text: string }
    | { type: 'blank' }
    | { type: 'line'; chorus: boolean; segments: Segment[] }
    | { type: 'measures'; chorus: boolean; measures: Measure[]; note: string | null; text: string | null };

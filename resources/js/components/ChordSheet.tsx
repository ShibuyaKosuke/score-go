import type { CSSProperties } from 'react';

import type { Block } from '@/types/chordpro';

import { cx } from './ui';

// | 単線 / || 複縦線 / |: リピート開始 / :| リピート終了...
export function Barline({ kind, className }: { kind: string; className?: string }) {
    return (
        <span className={cx('barline', kind !== '|' && kind !== '||' && 'is-repeat', className)} aria-hidden>
            {kind === '||' && (
                <>
                    <i />
                    <i />
                </>
            )}
            {kind === '|:' && (
                <>
                    <i className="thick" />
                    <i />
                    <b />
                </>
            )}
            {kind === ':|' && (
                <>
                    <b />
                    <i />
                    <i className="thick" />
                </>
            )}
            {kind === '|' && <i />}
        </span>
    );
}

export default function ChordSheet({
    blocks,
    display = (chord) => chord,
    style,
}: {
    blocks: Block[];
    display?: (chord: string) => string;
    style?: CSSProperties;
}) {
    return (
        <article className="chord-sheet" style={style}>
            {blocks.map((block, i) => {
                if (block.type === 'section') {
                    return (
                        <h2 key={i} className="chord-section">
                            {block.text}
                        </h2>
                    );
                }

                if (block.type === 'blank') {
                    return <div key={i} className="chord-blank" />;
                }

                if (block.type === 'measures') {
                    return (
                        <div key={i} className={cx('measure-line', block.chorus && 'is-chorus')}>
                            {block.measures.map((measure, j) => (
                                <span key={j} className="measure">
                                    {measure.left && <Barline kind={measure.left} />}
                                    <span className="measure-chords">
                                        {measure.chords.map((chord, k) => (
                                            <span key={k} className="measure-beat" style={chord.beats ? { flex: `${chord.beats} 1 0` } : undefined}>
                                                {chord.name !== null && (
                                                    <>
                                                        <span className="chord">{display(chord.name)}</span>
                                                        {chord.accent && (
                                                            <span className="chord-accent" title="アクセント">
                                                                &gt;
                                                            </span>
                                                        )}
                                                    </>
                                                )}
                                            </span>
                                        ))}
                                        {measure.note && <span className="measure-annotation">{measure.note}</span>}
                                    </span>
                                    {measure.right && <Barline kind={measure.right} />}
                                </span>
                            ))}
                            {block.note && <span className="measure-note">{block.note}</span>}
                            {block.text && <span className="measure-text">{block.text}</span>}
                        </div>
                    );
                }

                const hasChord = block.segments.some((s) => 'chord' in s && s.chord !== null);

                return (
                    <div key={i} className={cx('chord-line', hasChord && 'has-chords', block.chorus && 'is-chorus')}>
                        {block.segments.map((segment, j) =>
                            'bar' in segment ? (
                                <Barline key={j} kind={segment.bar} className="in-lyric" />
                            ) : (
                                <span key={j} className="chord-seg">
                                    {hasChord && <span className="chord">{segment.chord !== null ? display(segment.chord) : ''}</span>}
                                    <span className="lyric">{segment.lyric}</span>
                                </span>
                            ),
                        )}
                    </div>
                );
            })}
        </article>
    );
}

'use client';

import { useState, useEffect, useCallback } from 'react';
import { Article } from '@/lib/api';
import SpeechBubble from './SpeechBubble';

interface NewsSegmentProps {
    article: Article;
    onComplete: () => void;
}

const TITLE_DURATION = 2500;
const SECTION_DURATION = 6000;
const FADE_OUT_DURATION = 1200;

const sections = [
    { key: 'summary_intro' as const, label: '導入', icon: '🟢', color: '#22c55e', position: 'top-left' as const },
    { key: 'summary_body' as const, label: '展開', icon: '🔵', color: '#3b82f6', position: 'top-right' as const },
    { key: 'summary_turn' as const, label: '転換', icon: '🟡', color: '#eab308', position: 'bottom-left' as const },
    { key: 'summary_conclusion' as const, label: '結論', icon: '🔴', color: '#ef4444', position: 'bottom-right' as const },
];

type Phase = 'title' | 'section-0' | 'section-1' | 'section-2' | 'section-3' | 'fadeout' | 'done';

export default function NewsSegment({ article, onComplete }: NewsSegmentProps) {
    const [phase, setPhase] = useState<Phase>('title');
    const [titleVisible, setTitleVisible] = useState(false);
    const [visibleSections, setVisibleSections] = useState<boolean[]>([false, false, false, false]);

    const advancePhase = useCallback(() => {
        setPhase((prev) => {
            switch (prev) {
                case 'title':
                    return 'section-0';
                case 'section-0':
                    return 'section-1';
                case 'section-1':
                    return 'section-2';
                case 'section-2':
                    return 'section-3';
                case 'section-3':
                    return 'fadeout';
                case 'fadeout':
                    return 'done';
                default:
                    return prev;
            }
        });
    }, []);

    // Phase transitions
    useEffect(() => {
        let timer: ReturnType<typeof setTimeout>;

        switch (phase) {
            case 'title':
                // タイトル表示開始
                setTimeout(() => setTitleVisible(true), 100);
                timer = setTimeout(advancePhase, TITLE_DURATION);
                break;

            case 'section-0':
            case 'section-1':
            case 'section-2':
            case 'section-3': {
                const idx = parseInt(phase.split('-')[1]);
                // セクションを表示
                setVisibleSections((prev) => {
                    const next = [...prev];
                    next[idx] = true;
                    return next;
                });
                timer = setTimeout(advancePhase, SECTION_DURATION);
                break;
            }

            case 'fadeout':
                timer = setTimeout(advancePhase, FADE_OUT_DURATION);
                break;

            case 'done':
                onComplete();
                break;
        }

        return () => clearTimeout(timer);
    }, [phase, advancePhase, onComplete]);

    const isFadingOut = phase === 'fadeout' || phase === 'done';

    return (
        <div className={`news-segment ${isFadingOut ? 'segment-fadeout' : ''}`}>
            {/* テロップ: タイトル */}
            <div className={`segment-title-bar ${titleVisible ? 'title-visible' : ''}`}>
                <div className="segment-source-badge" style={{ '--badge-color': getSourceColor(article.source) } as React.CSSProperties}>
                    {article.source.toUpperCase()}
                </div>
                <h1 className="segment-title">{article.title}</h1>
            </div>

            {/* 吹き出し4つ */}
            <div className="segment-bubbles">
                {sections.map((sec, i) => {
                    const text = article[sec.key];
                    if (!text) return null;
                    return (
                        <SpeechBubble
                            key={sec.key}
                            text={text}
                            label={sec.label}
                            icon={sec.icon}
                            color={sec.color}
                            position={sec.position}
                            visible={visibleSections[i]}
                        />
                    );
                })}
            </div>
        </div>
    );
}

function getSourceColor(source: string): string {
    switch (source.toLowerCase()) {
        case 'zenn': return '#3ea8ff';
        case 'qiita': return '#55c500';
        case 'hackernews': return '#ff6600';
        default: return '#888';
    }
}

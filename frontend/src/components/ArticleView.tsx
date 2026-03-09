'use client';

import { Article } from '@/lib/api';
import SourceBadge from './SourceBadge';

interface ArticleViewProps {
    article: Article;
}

const sections = [
    { key: 'summary_intro' as const, label: '導入', icon: '🟢', color: '#22c55e' },
    { key: 'summary_body' as const, label: '展開', icon: '🔵', color: '#3b82f6' },
    { key: 'summary_turn' as const, label: '転換', icon: '🟡', color: '#eab308' },
    { key: 'summary_conclusion' as const, label: '結論', icon: '🔴', color: '#ef4444' },
];

export default function ArticleView({ article }: ArticleViewProps) {
    const timeAgo = getTimeAgo(article.published_at);

    const hasSections = sections.some((s) => article[s.key]);

    return (
        <div className="article-view">
            <div className="article-meta">
                <SourceBadge source={article.source} />
                <span className="article-time">{timeAgo}</span>
            </div>

            <h1 className="article-title">{article.title}</h1>

            {hasSections ? (
                <div className="article-sections">
                    {sections.map((section) => {
                        const text = article[section.key];
                        if (!text) return null;
                        return (
                            <div
                                key={section.key}
                                className="article-section"
                                style={{ '--section-color': section.color } as React.CSSProperties}
                            >
                                <div className="article-section-label">
                                    <span className="article-section-icon">{section.icon}</span>
                                    <span className="article-section-name">{section.label}</span>
                                </div>
                                <p className="article-section-text">{text}</p>
                            </div>
                        );
                    })}
                </div>
            ) : (
                <div className="article-fallback">
                    <p className="article-fallback-text">{article.summary}</p>
                </div>
            )}
        </div>
    );
}

function getTimeAgo(dateString: string): string {
    const date = new Date(dateString);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMin = Math.floor(diffMs / 60000);
    const diffHour = Math.floor(diffMin / 60);
    const diffDay = Math.floor(diffHour / 24);

    if (diffMin < 1) return 'たった今';
    if (diffMin < 60) return `${diffMin}分前`;
    if (diffHour < 24) return `${diffHour}時間前`;
    return `${diffDay}日前`;
}

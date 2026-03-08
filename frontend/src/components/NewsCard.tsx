import { Article } from '@/lib/api';
import SourceBadge from './SourceBadge';

interface NewsCardProps {
    article: Article;
    index: number;
}

export default function NewsCard({ article, index }: NewsCardProps) {
    const timeAgo = getTimeAgo(article.published_at);

    return (
        <div
            className="news-card"
            style={{ animationDelay: `${index * 0.1}s` }}
        >
            <div className="news-card-header">
                <SourceBadge source={article.source} />
                <span className="news-card-time">{timeAgo}</span>
            </div>
            <h3 className="news-card-title">{article.title}</h3>
            <p className="news-card-summary">{article.summary}</p>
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

interface SourceBadgeProps {
    source: string;
}

const sourceConfig: Record<string, { label: string; color: string; icon: string }> = {
    hackernews: { label: 'HN', color: '#ff6600', icon: '🔶' },
    zenn: { label: 'Zenn', color: '#3ea8ff', icon: '📘' },
    qiita: { label: 'Qiita', color: '#55c500', icon: '🟢' },
};

export default function SourceBadge({ source }: SourceBadgeProps) {
    const config = sourceConfig[source] || { label: source, color: '#888', icon: '📰' };

    return (
        <span
            className="source-badge"
            style={{ '--badge-color': config.color } as React.CSSProperties}
        >
            <span className="source-badge-icon">{config.icon}</span>
            <span className="source-badge-label">{config.label}</span>
        </span>
    );
}

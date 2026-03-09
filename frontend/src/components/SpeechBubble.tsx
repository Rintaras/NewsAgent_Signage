'use client';

interface SpeechBubbleProps {
    text: string;
    label: string;
    icon: string;
    color: string;
    position: 'top-left' | 'top-right' | 'bottom-left' | 'bottom-right';
    visible: boolean;
}

export default function SpeechBubble({
    text,
    label,
    icon,
    color,
    position,
    visible,
}: SpeechBubbleProps) {
    const posClass = `bubble-${position}`;

    return (
        <div
            className={`speech-bubble ${posClass} ${visible ? 'bubble-visible' : 'bubble-hidden'}`}
            style={{ '--bubble-color': color } as React.CSSProperties}
        >
            <div className="bubble-label">
                <span className="bubble-icon">{icon}</span>
                <span className="bubble-label-text">{label}</span>
            </div>
            <p className="bubble-text">{text}</p>
            <div className="bubble-tail" />
        </div>
    );
}

'use client';

import Image from 'next/image';

export default function NewsCaster() {
    return (
        <div className="caster-container">
            <div className="caster-glow" />
            <Image
                src="/caster.png"
                alt="News Caster"
                width={200}
                height={200}
                className="caster-image"
                priority
            />
        </div>
    );
}

'use client';

import { useState, useEffect, useCallback, useMemo } from 'react';
import dynamic from 'next/dynamic';
import Image from 'next/image';
import Clock from '@/components/Clock';
import { useNews } from '@/hooks/useNews';
import { Article } from '@/lib/api';

const ParticleBackground = dynamic(
  () => import('@/components/ParticleBackground'),
  { ssr: false }
);

const TRANSITION_DELAY = 1500;  // セクション間の最小間隔

type SectionKey = 'summary_intro' | 'summary_body' | 'summary_turn' | 'summary_conclusion';

const sectionDefs: { key: SectionKey; label: string; icon: string; color: string }[] = [
  { key: 'summary_intro', label: '導入', icon: '🟢', color: '#22c55e' },
  { key: 'summary_body', label: '展開', icon: '🔵', color: '#3b82f6' },
  { key: 'summary_turn', label: '転換', icon: '🟡', color: '#eab308' },
  { key: 'summary_conclusion', label: '結論', icon: '🔴', color: '#ef4444' },
];

function getSourceIcon(source: string): { letter: string; className: string } {
  switch (source.toLowerCase()) {
    case 'zenn':
      return { letter: 'Z', className: 'topic-source-zenn' };
    case 'qiita':
      return { letter: 'Q', className: 'topic-source-qiita' };
    case 'hackernews':
      return { letter: 'Y', className: 'topic-source-hn' };
    default:
      return { letter: '?', className: 'topic-source-default' };
  }
}

export default function SignagePage() {
  const { articles, loading } = useNews();
  const [currentIndex, setCurrentIndex] = useState(0);
  const [activeSectionIndex, setActiveSectionIndex] = useState(-1);
  const [speechVisible, setSpeechVisible] = useState(false);

  const currentArticle = articles[currentIndex];

  // 有効なセクション一覧を取得
  const activeSections = useMemo(() => {
    if (!currentArticle) return [];
    return sectionDefs.filter((s) => currentArticle[s.key]);
  }, [currentArticle]);

  // 次のトピックへ進む
  const advanceTopic = useCallback(() => {
    setSpeechVisible(false);
    setActiveSectionIndex(-1);

    setTimeout(() => {
      setCurrentIndex((prev) => (prev + 1) % articles.length);
    }, 800);
  }, [articles.length]);

  // セクション進行タイマー
  useEffect(() => {
    if (!currentArticle || activeSections.length === 0) return;

    // 初期表示
    const initTimer = setTimeout(() => {
      setActiveSectionIndex(0);
      setSpeechVisible(true);
    }, 1000);

    return () => clearTimeout(initTimer);
  }, [currentArticle, activeSections.length, currentIndex]);

  // 現在のセクション情報とテキスト
  const currentSection = activeSections[activeSectionIndex] || null;
  const currentSpeechText = currentSection && currentArticle
    ? currentArticle[currentSection.key]
    : '';

  // セクション切替タイマー
  useEffect(() => {
    if (activeSectionIndex < 0 || !currentArticle) return;

    // 現在のテキスト長に応じて表示時間を動的に計算
    // 例：1文字あたり130ms、最低6000ms（6秒）、最高15000ms（15秒）
    const textLength = currentSpeechText.length || 0;
    const dynamicDuration = Math.min(15000, Math.max(6000, textLength * 130));

    const timer = setTimeout(() => {
      if (activeSectionIndex < activeSections.length - 1) {
        // 次のセクションへ
        setSpeechVisible(false);
        setTimeout(() => {
          setActiveSectionIndex((prev) => prev + 1);
          setSpeechVisible(true);
        }, 500);
      } else {
        // 全セクション完了 → 次のトピック
        advanceTopic();
      }
    }, dynamicDuration);

    return () => clearTimeout(timer);
  }, [activeSectionIndex, activeSections.length, currentArticle, advanceTopic, currentSpeechText]);

  // 次の記事一覧（最大5件）
  const upcomingArticles = useMemo(() => {
    if (articles.length <= 1) return [];
    const result: Article[] = [];
    for (let i = 1; i <= Math.min(5, articles.length - 1); i++) {
      result.push(articles[(currentIndex + i) % articles.length]);
    }
    return result;
  }, [articles, currentIndex]);

  return (
    <>
      <ParticleBackground />
      <main className="signage-main">
        {/* ヘッダー */}
        <header className="header-bar">
          <div className="header-left">
            <div className="header-live">
              <span className="live-dot" />
              <span className="live-text">LIVE</span>
            </div>
          </div>
          <div className="header-center">
            <Clock />
          </div>
          <div className="header-right">
            <span className="header-source-tab" style={{ '--tab-color': 'var(--hn-color)' } as React.CSSProperties}>
              Hacker News
            </span>
            <span className="header-source-tab" style={{ '--tab-color': 'var(--zenn-color)' } as React.CSSProperties}>
              Zenn
            </span>
            <span className="header-source-tab" style={{ '--tab-color': 'var(--qiita-color)' } as React.CSSProperties}>
              Qiita
            </span>
          </div>
        </header>

        {/* メインコンテンツ */}
        {loading || articles.length === 0 ? (
          <div className="content-area">
            <div className="loading-container">
              <div className="loading-spinner" />
              <div className="loading-text">ニュースを取得中...</div>
            </div>
          </div>
        ) : (
          <div className="content-area">
            {/* 左: キャスター + 吹き出し */}
            <div className="caster-panel">
              {/* 吹き出し */}
              <div className={`caster-speech ${speechVisible ? 'speech-visible' : 'speech-hidden'}`}>
                {currentSection && (
                  <div className="speech-card">
                    <div className="speech-label">
                      <span className="speech-icon">{currentSection.icon}</span>
                      <span className="speech-label-text" style={{ color: currentSection.color }}>
                        {currentSection.label}
                      </span>
                    </div>
                    <p className="speech-content">{currentSpeechText}</p>
                  </div>
                )}
              </div>

              {/* キャスター画像 */}
              <div className="caster-image-wrapper">
                <div className="caster-glow" />
                <Image
                  src="/caster-transparent.png"
                  alt="News Caster"
                  width={420}
                  height={420}
                  className="caster-img"
                  priority
                />
              </div>
            </div>

            {/* 右: 記事パネル */}
            <div className="articles-panel">
              {/* 現在のトピック */}
              {currentArticle && (
                <div className="current-topic">
                  <div className="current-topic-header">
                    {(() => {
                      const src = getSourceIcon(currentArticle.source);
                      return (
                        <div className={`topic-source-icon ${src.className}`}>
                          {src.letter}
                        </div>
                      );
                    })()}
                    <h1 className="current-topic-title">{currentArticle.title}</h1>
                  </div>
                  <p className="current-topic-summary">
                    {currentArticle.summary || currentArticle.summary_intro}
                  </p>
                  {/* セクション進捗 */}
                  <div className="section-progress">
                    {sectionDefs.map((sec, i) => {
                      const isActive = activeSections.findIndex(s => s.key === sec.key) <= activeSectionIndex
                        && activeSections.findIndex(s => s.key === sec.key) >= 0;
                      return (
                        <div
                          key={sec.key}
                          className={`section-dot ${isActive ? 'dot-active' : 'dot-inactive'}`}
                          style={{ '--dot-color': sec.color } as React.CSSProperties}
                        >
                          {sec.icon} {sec.label}
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}

              {/* 次のトピック一覧 */}
              <div className="topic-list">
                <div className="topic-list-title">UP NEXT</div>
                <div className="topic-list-scroll">
                  {upcomingArticles.map((article, i) => {
                    const src = getSourceIcon(article.source);
                    return (
                      <div
                        key={`${article.title}-${i}`}
                        className={`topic-card ${i === 0 ? 'card-next' : ''}`}
                        style={{ animationDelay: `${i * 0.08}s` }}
                      >
                        <div className={`topic-card-icon ${src.className}`}>
                          {src.letter}
                        </div>
                        <div style={{ flex: 1, minWidth: 0 }}>
                          <div className="topic-card-title">{article.title}</div>
                          <div className="topic-card-desc">
                            {article.summary_intro || article.summary || ''}
                          </div>
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            </div>
          </div>
        )}

        {/* フッター */}
        <footer className="footer-bar">
          <span className="footer-brand">TECH NEWS AGENT</span>
          <span className="footer-ticker">
            {articles.length > 0
              ? `${currentIndex + 1} / ${articles.length} トピック`
              : ''}
          </span>
        </footer>
      </main>
    </>
  );
}

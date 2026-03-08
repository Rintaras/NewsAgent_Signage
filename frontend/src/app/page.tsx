'use client';

import { useState, useEffect, useCallback } from 'react';
import dynamic from 'next/dynamic';
import Clock from '@/components/Clock';
import NewsCard from '@/components/NewsCard';
import { useNews } from '@/hooks/useNews';

// Three.js は SSR 非対応のため動的インポート
const ParticleBackground = dynamic(
  () => import('@/components/ParticleBackground'),
  { ssr: false }
);

const CARDS_PER_PAGE = 4;
const ROTATION_INTERVAL = 10000; // 10秒

export default function SignagePage() {
  const { articles, loading, lastUpdated } = useNews();
  const [currentPage, setCurrentPage] = useState(0);

  const totalPages = Math.max(1, Math.ceil(articles.length / CARDS_PER_PAGE));

  // 自動ローテーション
  useEffect(() => {
    if (articles.length <= CARDS_PER_PAGE) return;

    const interval = setInterval(() => {
      setCurrentPage((prev) => (prev + 1) % totalPages);
    }, ROTATION_INTERVAL);

    return () => clearInterval(interval);
  }, [articles.length, totalPages]);

  const currentArticles = articles.slice(
    currentPage * CARDS_PER_PAGE,
    (currentPage + 1) * CARDS_PER_PAGE
  );

  const getNextUpdateText = () => {
    if (!lastUpdated) return '取得中...';
    const nextUpdate = new Date(lastUpdated.getTime() + 60 * 1000);
    const diff = Math.max(0, Math.floor((nextUpdate.getTime() - Date.now()) / 1000));
    if (diff <= 0) return '更新中...';
    return `次の更新: ${diff}秒後`;
  };

  const [updateText, setUpdateText] = useState('取得中...');

  useEffect(() => {
    const timer = setInterval(() => {
      setUpdateText(getNextUpdateText());
    }, 1000);
    return () => clearInterval(timer);
  });

  return (
    <>
      <ParticleBackground />
      <main className="signage-main">
        <Clock />

        {loading ? (
          <div className="loading-container">
            <div className="loading-spinner" />
            <div className="loading-text">ニュースを取得中...</div>
          </div>
        ) : articles.length === 0 ? (
          <div className="loading-container">
            <div className="loading-text">ニュースを準備中です</div>
          </div>
        ) : (
          <>
            <div className="news-grid" key={currentPage}>
              {currentArticles.map((article, index) => (
                <NewsCard
                  key={article.id}
                  article={article}
                  index={index}
                />
              ))}
            </div>

            {totalPages > 1 && (
              <div className="page-indicator">
                {Array.from({ length: totalPages }, (_, i) => (
                  <button
                    key={i}
                    className={`page-dot ${i === currentPage ? 'active' : ''}`}
                    onClick={() => setCurrentPage(i)}
                  />
                ))}
              </div>
            )}
          </>
        )}

        <footer className="signage-footer">
          <div className="signage-footer-brand">
            Tech News Agent
          </div>
          <div className="signage-footer-status">
            {articles.length > 0 && `${articles.length}件のニュース`}
            {' | '}
            {updateText}
          </div>
        </footer>
      </main>
    </>
  );
}

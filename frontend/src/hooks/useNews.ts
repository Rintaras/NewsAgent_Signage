'use client';

import { useState, useEffect, useCallback } from 'react';
import { Article, fetchArticles } from '@/lib/api';

const POLL_INTERVAL = 60 * 1000; // 60秒

export function useNews() {
    const [articles, setArticles] = useState<Article[]>([]);
    const [loading, setLoading] = useState(true);
    const [lastUpdated, setLastUpdated] = useState<Date | null>(null);

    const refresh = useCallback(async () => {
        try {
            const data = await fetchArticles();
            if (data.length > 0) {
                setArticles(data);
                setLastUpdated(new Date());
            }
        } catch (error) {
            console.error('Failed to refresh articles:', error);
        } finally {
            setLoading(false);
        }
    }, []);

    useEffect(() => {
        refresh();
        const interval = setInterval(refresh, POLL_INTERVAL);
        return () => clearInterval(interval);
    }, [refresh]);

    return { articles, loading, lastUpdated, refresh };
}

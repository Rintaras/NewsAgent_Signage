const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

export interface Article {
  id: string;
  title: string;
  summary: string;
  summary_intro: string;
  summary_body: string;
  summary_turn: string;
  summary_conclusion: string;
  url: string;
  source: string;
  category: string;
  published_at: string;
  fetched_at: string;
}

export async function fetchArticles(): Promise<Article[]> {
  try {
    const res = await fetch(`${API_BASE_URL}/api/articles`, {
      cache: 'no-store',
    });
    if (!res.ok) {
      throw new Error(`API error: ${res.status}`);
    }
    return await res.json();
  } catch (error) {
    console.error('Failed to fetch articles:', error);
    return [];
  }
}

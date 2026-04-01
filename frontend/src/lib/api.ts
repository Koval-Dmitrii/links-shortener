const API_BASE = '/api/v1';

export interface ShortenResponse {
  code: string;
  short_url: string;
}

export interface ApiError {
  error: string;
}

export async function shortenUrl(url: string): Promise<ShortenResponse> {
  let response: Response;
  
  try {
    response = await fetch(`${API_BASE}/shorten`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ url }),
    });
  } catch {
    throw new Error('Сервер недоступен.');
  }

  if (!response.ok) {
    try {
      const error: ApiError = await response.json();
      throw new Error(error.error || 'Не удалось сократить ссылку');
    } catch {
      throw new Error(`Ошибка сервера: ${response.status}`);
    }
  }

  return response.json();
}

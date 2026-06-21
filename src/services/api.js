import axios from 'axios';

export const API_BASE = import.meta.env.VITE_API_BASE || 'https://api.example.com';
const API_KEY_STORAGE_KEY = 'aurora_api_key';

export function getApiKey() {
  return localStorage.getItem(API_KEY_STORAGE_KEY) || import.meta.env.VITE_API_KEY || '';
}

export function setApiKey(apiKey) {
  const normalized = apiKey.trim();
  if (normalized) {
    localStorage.setItem(API_KEY_STORAGE_KEY, normalized);
  } else {
    localStorage.removeItem(API_KEY_STORAGE_KEY);
  }
}

function authorizationHeaders() {
  const apiKey = getApiKey();
  return apiKey ? { Authorization: `Bearer ${apiKey}` } : {};
}

export const api = axios.create({
  baseURL: API_BASE,
  timeout: 30000,
  withCredentials: true,
});

api.interceptors.request.use((config) => {
  config.headers = { ...config.headers, ...authorizationHeaders() };
  return config;
});

export async function fetchModels() {
  const { data } = await api.get('/v1/models');
  return data?.data || data || [];
}

export async function fetchUserProfile() {
  const { data } = await api.get('/api/user/profile');
  return data?.data || data;
}

export async function fetchUserUsage() {
  const { data } = await api.get('/api/user/usage');
  return data?.data || data;
}

export async function streamChatCompletion({ model, messages, signal, onToken }) {
  const response = await fetch(`${API_BASE}/v1/chat/completions`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...authorizationHeaders(),
    },
	credentials: 'include',
    body: JSON.stringify({
      model,
      messages,
      stream: true,
    }),
    signal,
  });

  if (!response.ok || !response.body) {
    throw new Error(`Chat completion failed with ${response.status}`);
  }

  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';

  while (true) {
    const { value, done } = await reader.read();
    if (done) break;

    buffer += decoder.decode(value, { stream: true });
    const lines = buffer.split('\n');
    buffer = lines.pop() || '';

    for (const rawLine of lines) {
      const line = rawLine.trim();
      if (!line.startsWith('data:')) continue;

      const payload = line.slice(5).trim();
      if (payload === '[DONE]') return;

      try {
        const json = JSON.parse(payload);
        const token = json.choices?.[0]?.delta?.content || json.choices?.[0]?.text || '';
        if (token) onToken(token);
      } catch {
        if (payload) onToken(payload);
      }
    }
  }
}

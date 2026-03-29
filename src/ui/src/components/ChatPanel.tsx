import { useEffect, useRef, useState } from 'react';
import { icons } from '../icons';
import { apiClient } from '../api/client';

const CHAT_STORAGE_KEY = 'caravela.chat.history.v1';
const MAX_STORED_MESSAGES = 200;

type ChatMessage = { id: string; role: 'user' | 'assistant'; text: string };

function newId(): string {
  return globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

function parseStored(raw: string | null): ChatMessage[] {
  if (!raw) return [];
  try {
    const data = JSON.parse(raw) as unknown;
    if (!Array.isArray(data)) return [];
    const out: ChatMessage[] = [];
    for (let i = 0; i < data.length; i++) {
      const x = data[i];
      if (!x || typeof x !== 'object') continue;
      const o = x as Record<string, unknown>;
      const role = o.role === 'user' ? 'user' : o.role === 'assistant' ? 'assistant' : null;
      if (!role || typeof o.text !== 'string') continue;
      out.push({
        id: typeof o.id === 'string' ? o.id : `legacy-${i}-${newId()}`,
        role,
        text: o.text,
      });
    }
    return out.slice(-MAX_STORED_MESSAGES);
  } catch {
    return [];
  }
}

function loadFromStorage(): ChatMessage[] {
  if (typeof window === 'undefined') return [];
  return parseStored(localStorage.getItem(CHAT_STORAGE_KEY));
}

function saveToStorage(messages: ChatMessage[]) {
  if (typeof window === 'undefined') return;
  try {
    const trimmed = messages.slice(-MAX_STORED_MESSAGES);
    localStorage.setItem(CHAT_STORAGE_KEY, JSON.stringify(trimmed));
  } catch {
    // quota or private mode — best effort
  }
}

export function ChatPanel() {
  const [messages, setMessages] = useState<ChatMessage[]>(loadFromStorage);
  const [draft, setDraft] = useState('');
  const [sending, setSending] = useState(false);
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    saveToStorage(messages);
  }, [messages]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, sending]);

  const clearHistory = () => {
    setMessages([]);
    if (typeof window !== 'undefined') {
      try {
        localStorage.removeItem(CHAT_STORAGE_KEY);
      } catch {
        /* ignore */
      }
    }
  };

  const send = async () => {
    const text = draft.trim();
    if (!text || sending) return;
    setDraft('');
    const userMsg: ChatMessage = { id: newId(), role: 'user', text };
    setMessages((m) => [...m, userMsg]);
    setSending(true);
    try {
      const res = await apiClient.ragChat(text);
      setMessages((m) => [...m, { id: newId(), role: 'assistant', text: res.answer }]);
    } catch (e) {
      const msg = e instanceof Error ? e.message : 'Request failed';
      const is404 =
        msg === 'Not Found' ||
        msg.includes('404') ||
        msg.toLowerCase().includes('not found');
      setMessages((m) => [
        ...m,
        {
          id: newId(),
          role: 'assistant',
          text: is404
            ? 'The chat API is not on this server build. Stop the backend and start it again (e.g. Ctrl+C then `make dev-quick`) so it registers POST /api/v1/ai/rag/chat.'
            : msg.includes('AI features are disabled') || msg.includes('403')
              ? 'AI is disabled. Enable it under Settings → AI.'
              : msg,
        },
      ]);
    } finally {
      setSending(false);
    }
  };

  return (
    <div className="p-4 h-full flex flex-col min-h-0 max-w-3xl mx-auto">
      <div className="glass border-caravela-teal/30 rounded-lg p-4 mb-3 shrink-0">
        <div className="flex items-start gap-3">
          <svg viewBox={icons.MessageCircle.viewBox} fill="currentColor" className="w-9 h-9 text-caravela-teal shrink-0">
            <path d={icons.MessageCircle.path} />
          </svg>
          <div className="flex-1 min-w-0">
            <div className="flex items-start justify-between gap-2">
              <div className="text-sm font-medium text-foreground">Ask your integrations</div>
              {messages.length > 0 && (
                <button
                  type="button"
                  onClick={clearHistory}
                  className="text-xs text-muted-foreground hover:text-caravela-teal shrink-0 transition-colors"
                >
                  Clear history
                </button>
              )}
            </div>
            <p className="text-xs text-muted-foreground mt-1 leading-relaxed">
              Answers use RAG over synced data (PRs, issues, messages, and more). Run an integration sync and ensure Ollama is up with your embedding and chat models. History is kept on this device until you clear it.
            </p>
          </div>
        </div>
      </div>

      <div className="flex-1 min-h-0 flex flex-col glass border-border rounded-lg overflow-hidden">
        <div className="flex-1 overflow-y-auto p-3 space-y-3">
          {messages.length === 0 && !sending && (
            <p className="text-xs text-muted-foreground text-center py-8 px-2">
              Ask anything about your connected data—for example open pull requests or recent Slack threads.
            </p>
          )}
          {messages.map((msg) => (
            <div
              key={msg.id}
              className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'}`}
            >
              <div
                className={`max-w-[90%] rounded-lg px-3 py-2 text-sm whitespace-pre-wrap ${
                  msg.role === 'user'
                    ? 'bg-caravela-teal/20 text-foreground border border-caravela-teal/40'
                    : 'bg-muted/80 text-foreground border border-border'
                }`}
              >
                {msg.text}
              </div>
            </div>
          ))}
          {sending && (
            <div className="flex justify-start">
              <div className="rounded-lg px-3 py-2 text-xs text-muted-foreground border border-border bg-muted/50">
                Retrieving context and generating…
              </div>
            </div>
          )}
          <div ref={bottomRef} />
        </div>

        <div className="border-t border-border p-3 bg-card/50">
          <div className="flex gap-2 items-end">
            <textarea
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && !e.shiftKey) {
                  e.preventDefault();
                  void send();
                }
              }}
              placeholder="Type a question…"
              rows={2}
              disabled={sending}
              className="flex-1 resize-none rounded-md border border-border bg-background px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-1 focus:ring-caravela-teal disabled:opacity-60"
            />
            <button
              type="button"
              onClick={() => void send()}
              disabled={sending || !draft.trim()}
              className="shrink-0 px-4 py-2 rounded-md text-sm font-medium bg-caravela-teal text-white hover:bg-caravela-teal/90 disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
            >
              Send
            </button>
          </div>
          <p className="text-[10px] text-muted-foreground mt-2">Enter to send · Shift+Enter for newline</p>
        </div>
      </div>
    </div>
  );
}

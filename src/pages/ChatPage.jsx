import { AnimatePresence, motion } from 'framer-motion';
import { Bot, FileUp, Loader2, Paperclip, Send, Sparkles, Square, User } from 'lucide-react';
import { useMemo, useRef, useState } from 'react';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import rehypeHighlight from 'rehype-highlight';
import { models } from '../data/mockData.js';
import { streamChatCompletion } from '../services/api.js';

const seedMessages = [
  {
    role: 'assistant',
    content:
      '我是 Aurora Gateway 的测试助手。你可以切换模型、上传文件，并通过 OneAPI 兼容的 `/v1/chat/completions` 接口进行流式对话。',
  },
];

function MessageBubble({ message }) {
  const isUser = message.role === 'user';

  return (
    <motion.div
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      className={`flex gap-3 ${isUser ? 'justify-end' : 'justify-start'}`}
    >
      {!isUser && (
        <div className="grid size-9 shrink-0 place-items-center rounded-lg border border-cyan/20 bg-cyan/10">
          <Bot className="size-4 text-cyan" />
        </div>
      )}
      <div
        className={`max-w-[86%] rounded-2xl px-4 py-3 text-sm leading-6 ${
          isUser
            ? 'bg-white text-ink'
            : 'glass prose prose-invert prose-sm prose-pre:my-3 prose-p:my-2 prose-headings:text-white max-w-none text-slate-100'
        }`}
      >
        {isUser ? (
          <p className="whitespace-pre-wrap">{message.content}</p>
        ) : (
          <ReactMarkdown remarkPlugins={[remarkGfm]} rehypePlugins={[rehypeHighlight]}>
            {message.content}
          </ReactMarkdown>
        )}
      </div>
      {isUser && (
        <div className="grid size-9 shrink-0 place-items-center rounded-lg border border-white/20 bg-white/10">
          <User className="size-4 text-white" />
        </div>
      )}
    </motion.div>
  );
}

export function ChatPage() {
  const [selectedModel, setSelectedModel] = useState('GPT-5');
  const [messages, setMessages] = useState(seedMessages);
  const [input, setInput] = useState('');
  const [files, setFiles] = useState([]);
  const [isStreaming, setIsStreaming] = useState(false);
  const abortRef = useRef(null);

  const apiMessages = useMemo(
    () => messages.filter((message) => ['user', 'assistant'].includes(message.role)).map(({ role, content }) => ({ role, content })),
    [messages]
  );

  const handleFiles = (event) => {
    setFiles(Array.from(event.target.files || []));
  };

  const stopStream = () => {
    abortRef.current?.abort();
    setIsStreaming(false);
  };

  const sendMessage = async () => {
    const text = input.trim();
    if (!text || isStreaming) return;

    const fileContext = files.length ? `\n\n[Files]\n${files.map((file) => `- ${file.name} (${Math.round(file.size / 1024)}KB)`).join('\n')}` : '';
    const userMessage = { role: 'user', content: `${text}${fileContext}` };
    const assistantMessage = { role: 'assistant', content: '' };
    const nextMessages = [...messages, userMessage, assistantMessage];

    setMessages(nextMessages);
    setInput('');
    setFiles([]);
    setIsStreaming(true);
    abortRef.current = new AbortController();

    try {
      await streamChatCompletion({
        model: selectedModel,
        messages: [...apiMessages, userMessage],
        signal: abortRef.current.signal,
        onToken: (token) => {
          setMessages((current) => {
            const copy = [...current];
            copy[copy.length - 1] = { ...copy[copy.length - 1], content: copy[copy.length - 1].content + token };
            return copy;
          });
        },
      });
    } catch (error) {
      const fallback =
        error.name === 'AbortError'
          ? '\n\n已停止输出。'
          : `当前演示环境未连接真实后端，已保留 OneAPI 流式请求逻辑。\n\n\`\`\`js\nPOST /v1/chat/completions\nmodel: "${selectedModel}"\nstream: true\n\`\`\`\n\n你发送的是：${text}`;

      setMessages((current) => {
        const copy = [...current];
        copy[copy.length - 1] = { ...copy[copy.length - 1], content: copy[copy.length - 1].content + fallback };
        return copy;
      });
    } finally {
      setIsStreaming(false);
    }
  };

  return (
    <div className="grid min-h-[calc(100vh-8rem)] gap-5 lg:grid-cols-[280px_1fr]">
      <aside className="glass rounded-2xl p-4">
        <div className="mb-5 flex items-center gap-2">
          <Sparkles className="size-5 text-cyan" />
          <h2 className="font-semibold text-white">模型切换</h2>
        </div>
        <div className="space-y-2">
          {models.map((model) => (
            <button
              key={model.name}
              onClick={() => setSelectedModel(model.name)}
              className={`w-full rounded-xl border px-3 py-3 text-left transition ${
                selectedModel === model.name ? 'border-cyan/40 bg-cyan/10' : 'border-line bg-white/[0.035] hover:bg-white/[0.07]'
              }`}
            >
              <span className="block text-sm font-medium text-white">{model.name}</span>
              <span className="mt-1 block text-xs text-muted">{model.provider} · {model.latency}</span>
            </button>
          ))}
        </div>

        <div className="mt-5 rounded-xl border border-line bg-black/20 p-4">
          <p className="text-xs uppercase tracking-[0.22em] text-muted">Endpoint</p>
          <p className="mt-2 break-all font-mono text-xs text-cyan">POST /v1/chat/completions</p>
        </div>
      </aside>

      <section className="glass flex min-h-[680px] flex-col overflow-hidden rounded-2xl">
        <div className="flex items-center justify-between border-b border-line px-4 py-3">
          <div>
            <p className="text-sm font-semibold text-white">Chat Console</p>
            <p className="text-xs text-muted">Streaming · Markdown · Code Highlight</p>
          </div>
          <span className="rounded-full border border-line bg-white/[0.04] px-3 py-1 text-xs text-muted">{selectedModel}</span>
        </div>

        <div className="thin-scrollbar flex-1 space-y-5 overflow-y-auto p-4 sm:p-6">
          <AnimatePresence>
            {messages.map((message, index) => (
              <MessageBubble key={`${message.role}-${index}`} message={message} />
            ))}
          </AnimatePresence>
          {isStreaming && (
            <div className="flex items-center gap-2 text-sm text-muted">
              <Loader2 className="size-4 animate-spin text-cyan" />
              generating response
            </div>
          )}
        </div>

        <div className="border-t border-line p-4">
          {files.length > 0 && (
            <div className="mb-3 flex flex-wrap gap-2">
              {files.map((file) => (
                <span key={file.name} className="inline-flex items-center gap-2 rounded-full border border-line bg-white/[0.05] px-3 py-1 text-xs text-muted">
                  <Paperclip className="size-3" />
                  {file.name}
                </span>
              ))}
            </div>
          )}
          <div className="flex flex-col gap-3 rounded-2xl border border-line bg-black/25 p-3 sm:flex-row">
            <textarea
              value={input}
              onChange={(event) => setInput(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter' && !event.shiftKey) {
                  event.preventDefault();
                  sendMessage();
                }
              }}
              rows={2}
              placeholder="输入消息，Shift + Enter 换行"
              className="min-h-12 flex-1 resize-none border-0 bg-transparent px-2 py-2 text-sm text-white outline-none placeholder:text-muted"
            />
            <div className="flex items-center gap-2">
              <label className="grid size-11 cursor-pointer place-items-center rounded-xl border border-line bg-white/[0.05] text-muted transition hover:text-white">
                <FileUp className="size-4" />
                <input type="file" multiple className="hidden" onChange={handleFiles} />
              </label>
              {isStreaming ? (
                <button onClick={stopStream} className="grid size-11 place-items-center rounded-xl bg-white text-ink">
                  <Square className="size-4" />
                </button>
              ) : (
                <button onClick={sendMessage} className="grid size-11 place-items-center rounded-xl bg-cyan text-ink transition hover:bg-white">
                  <Send className="size-4" />
                </button>
              )}
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}

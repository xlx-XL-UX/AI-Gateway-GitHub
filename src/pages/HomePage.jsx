import { motion } from 'framer-motion';
import { ArrowRight, CheckCircle2, Cpu, Gauge, Radio, ShieldCheck, Zap } from 'lucide-react';
import { Link } from 'react-router-dom';
import { MetricCard } from '../components/MetricCard.jsx';
import { SectionHeader } from '../components/SectionHeader.jsx';
import { models, requestLogs } from '../data/mockData.js';
import { useTypewriter } from '../utils/useTypewriter.js';

const typedWords = ['OpenAI-compatible gateway', 'multi-model routing', 'enterprise AI control plane'];

function StatusPanel() {
  return (
    <div className="glass gradient-border rounded-2xl p-5">
      <div className="mb-5 flex items-center justify-between">
        <div>
          <p className="text-sm font-medium text-white">实时网关状态</p>
          <p className="text-xs text-muted">Last synced 2s ago</p>
        </div>
        <span className="flex items-center gap-2 rounded-full border border-emerald/25 bg-emerald/10 px-3 py-1 text-xs text-emerald">
          <span className="size-2 rounded-full bg-emerald animate-breath" />
          Operational
        </span>
      </div>
      <div className="grid grid-cols-3 gap-3">
        {[
          ['99.99%', 'Uptime'],
          ['218ms', 'P95'],
          ['18.6M', 'Tokens/h'],
        ].map(([value, label]) => (
          <div key={label} className="rounded-xl border border-line bg-white/[0.04] p-3">
            <p className="text-lg font-semibold text-white">{value}</p>
            <p className="mt-1 text-xs text-muted">{label}</p>
          </div>
        ))}
      </div>
      <div className="mt-5 space-y-3">
        {requestLogs.map((log) => (
          <div key={log.id} className="flex items-center justify-between rounded-xl border border-line bg-black/20 px-3 py-2 text-xs">
            <span className="font-mono text-white/80">{log.id}</span>
            <span className="text-muted">{log.model}</span>
            <span className={log.status === 200 ? 'text-emerald' : 'text-amber-300'}>{log.status}</span>
            <span className="text-muted">{log.time}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

export function HomePage() {
  const typed = useTypewriter(typedWords);

  return (
    <div className="space-y-16">
      <section className="grid min-h-[calc(100vh-8rem)] items-center gap-10 lg:grid-cols-[1.05fr_0.95fr]">
        <motion.div initial={{ opacity: 0, y: 24 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.5 }}>
          <div className="mb-6 inline-flex items-center gap-2 rounded-full border border-line bg-white/[0.05] px-3 py-1.5 text-xs text-muted">
            <Radio className="size-3.5 text-cyan" />
            OneAPI-compatible AI traffic gateway
          </div>
          <h1 className="max-w-4xl text-4xl font-semibold leading-tight text-white sm:text-6xl lg:text-7xl">
            商业级 AI API 中转站
            <span className="block bg-gradient-to-r from-cyan via-white to-emerald bg-clip-text text-transparent">
              {typed}
              <span className="ml-1 text-cyan">|</span>
            </span>
          </h1>
          <p className="mt-6 max-w-2xl text-base leading-7 text-muted sm:text-lg">
            统一管理 GPT-5、Claude、Gemini、DeepSeek、Grok 渠道，覆盖密钥池、路由、计费、审计、用户自助与管理后台。
          </p>
          <div className="mt-8 flex flex-col gap-3 sm:flex-row">
            <Link
              to="/chat"
              className="inline-flex items-center justify-center gap-2 rounded-xl bg-white px-5 py-3 text-sm font-semibold text-ink transition hover:bg-cyan"
            >
              进入控制台
              <ArrowRight className="size-4" />
            </Link>
            <Link
              to="/billing"
              className="inline-flex items-center justify-center rounded-xl border border-line bg-white/[0.05] px-5 py-3 text-sm text-white transition hover:bg-white/[0.09]"
            >
              查看套餐
            </Link>
          </div>
        </motion.div>
        <StatusPanel />
      </section>

      <section>
        <SectionHeader
          eyebrow="Models"
          title="模型展示"
          description="按供应商、延迟、上下文和单价维度聚合，便于前台展示与后台路由策略联动。"
        />
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-5">
          {models.map((model) => (
            <div key={model.name} className="glass rounded-xl p-5 transition hover:-translate-y-1 hover:border-cyan/35">
              <div className="mb-5 flex items-center justify-between">
                <Cpu className="size-5 text-cyan" />
                <span className="rounded-full border border-line px-2 py-1 text-[11px] text-muted">{model.status}</span>
              </div>
              <h3 className="text-lg font-semibold text-white">{model.name}</h3>
              <p className="mt-1 text-sm text-muted">{model.provider}</p>
              <div className="mt-5 space-y-2 text-sm">
                <p className="flex justify-between text-muted">
                  <span>Latency</span>
                  <span className="text-white">{model.latency}</span>
                </p>
                <p className="flex justify-between text-muted">
                  <span>Context</span>
                  <span className="text-white">{model.context}</span>
                </p>
                <p className="flex justify-between text-muted">
                  <span>Price</span>
                  <span className="text-white">{model.price}</span>
                </p>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className="grid gap-4 md:grid-cols-3">
        <MetricCard label="Requests" value="128.4M" detail="跨渠道请求自动降级与重试" accent="cyan" />
        <MetricCard label="Security" value="SOC-ready" detail="密钥隔离、审计日志、权限分层" accent="violet" />
        <MetricCard label="Billing" value="Realtime" detail="Token 计量、余额扣费、返佣追踪" accent="emerald" />
      </section>

      <section className="glass rounded-2xl p-6 md:p-8">
        <div className="grid gap-6 lg:grid-cols-3">
          {[
            [Zap, '智能路由', '按模型、价格、延迟、错误率自动选择最优渠道。'],
            [ShieldCheck, 'Key 池管理', '支持供应商密钥池、权重、限流、熔断与健康检查。'],
            [Gauge, '实时观测', '请求日志、Token 统计、收入统计和渠道状态统一呈现。'],
          ].map(([Icon, title, text]) => (
            <div key={title} className="rounded-xl border border-line bg-white/[0.035] p-5">
              <Icon className="mb-4 size-5 text-cyan" />
              <h3 className="font-semibold text-white">{title}</h3>
              <p className="mt-2 text-sm leading-6 text-muted">{text}</p>
              <CheckCircle2 className="mt-5 size-4 text-emerald" />
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}

import { Activity, DatabaseZap, KeyRound, Route, Users } from 'lucide-react';
import { MetricCard } from '../components/MetricCard.jsx';
import { SectionHeader } from '../components/SectionHeader.jsx';
import { UsageChart } from '../components/UsageChart.jsx';
import { models, requestLogs, usageSeries } from '../data/mockData.js';

const users = [
  { email: 'ops@nova.ai', plan: 'Enterprise', tokens: '921M', status: 'active' },
  { email: 'team@vector.dev', plan: 'Scale', tokens: '242M', status: 'active' },
  { email: 'demo@studio.app', plan: 'Starter', tokens: '12M', status: 'review' },
];

const channels = [
  { name: 'OpenAI Primary', model: 'GPT-5', weight: 60, health: '99.99%', capacity: 86 },
  { name: 'Anthropic SG', model: 'Claude', weight: 35, health: '99.94%', capacity: 74 },
  { name: 'DeepSeek HK', model: 'DeepSeek', weight: 25, health: '99.82%', capacity: 63 },
  { name: 'xAI Relay', model: 'Grok', weight: 20, health: '99.77%', capacity: 58 },
];

export function AdminPage() {
  return (
    <div className="space-y-8">
      <SectionHeader
        eyebrow="Admin"
        title="管理后台"
        description="覆盖用户管理、Key 池、渠道、请求日志、Token 统计和收入看板。"
      />

      <div className="grid gap-4 md:grid-cols-4">
        <MetricCard label="Revenue" value="$48.2K" detail="MRR +18.6%" accent="emerald" />
        <MetricCard label="Users" value="12,840" detail="320 new this week" accent="cyan" />
        <MetricCard label="Keys" value="684" detail="21 degraded" accent="violet" />
        <MetricCard label="Tokens" value="9.8B" detail="Last 30 days" accent="cyan" />
      </div>

      <div className="grid gap-5 xl:grid-cols-[1fr_420px]">
        <section className="glass rounded-2xl p-6">
          <div className="mb-5 flex items-center gap-2">
            <Users className="size-5 text-cyan" />
            <h2 className="font-semibold text-white">用户管理</h2>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full min-w-[640px] text-left text-sm">
              <thead className="text-xs uppercase tracking-[0.18em] text-muted">
                <tr className="border-b border-line">
                  <th className="py-3">User</th>
                  <th>Plan</th>
                  <th>Tokens</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {users.map((user) => (
                  <tr key={user.email} className="border-b border-line/70">
                    <td className="py-4 text-white">{user.email}</td>
                    <td className="text-muted">{user.plan}</td>
                    <td className="text-white">{user.tokens}</td>
                    <td>
                      <span className="rounded-full border border-line bg-white/[0.04] px-2 py-1 text-xs text-muted">{user.status}</span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section className="glass rounded-2xl p-6">
          <div className="mb-5 flex items-center gap-2">
            <DatabaseZap className="size-5 text-emerald" />
            <h2 className="font-semibold text-white">Key 池管理</h2>
          </div>
          <div className="space-y-3">
            {channels.map((channel) => (
              <div key={channel.name} className="rounded-xl border border-line bg-white/[0.035] p-4">
                <div className="flex justify-between text-sm">
                  <span className="text-white">{channel.name}</span>
                  <span className="text-muted">{channel.health}</span>
                </div>
                <div className="mt-3 h-2 rounded-full bg-white/[0.06]">
                  <div className="h-full rounded-full bg-gradient-to-r from-cyan to-emerald" style={{ width: `${channel.capacity}%` }} />
                </div>
              </div>
            ))}
          </div>
        </section>
      </div>

      <div className="grid gap-5 lg:grid-cols-2">
        <section className="glass rounded-2xl p-6">
          <div className="mb-5 flex items-center gap-2">
            <Route className="size-5 text-cyan" />
            <h2 className="font-semibold text-white">渠道管理</h2>
          </div>
          <div className="space-y-3">
            {channels.map((channel) => (
              <div key={channel.name} className="grid gap-3 rounded-xl border border-line bg-white/[0.035] p-4 text-sm sm:grid-cols-4">
                <span className="text-white">{channel.name}</span>
                <span className="text-muted">{channel.model}</span>
                <span className="text-white">Weight {channel.weight}</span>
                <span className="text-emerald sm:text-right">{channel.health}</span>
              </div>
            ))}
          </div>
        </section>

        <section className="glass rounded-2xl p-6">
          <div className="mb-5 flex items-center gap-2">
            <Activity className="size-5 text-violet" />
            <h2 className="font-semibold text-white">请求日志</h2>
          </div>
          <div className="space-y-3">
            {requestLogs.map((log) => (
              <div key={log.id} className="grid gap-3 rounded-xl border border-line bg-black/20 p-4 text-sm sm:grid-cols-5">
                <span className="font-mono text-muted">{log.id}</span>
                <span className="text-white">{log.model}</span>
                <span className={log.status === 200 ? 'text-emerald' : 'text-amber-300'}>{log.status}</span>
                <span className="text-muted">{log.tokens}</span>
                <span className="text-white sm:text-right">{log.cost}</span>
              </div>
            ))}
          </div>
        </section>
      </div>

      <section className="glass rounded-2xl p-6">
        <div className="mb-5 flex items-center gap-2">
          <KeyRound className="size-5 text-cyan" />
          <h2 className="font-semibold text-white">Token 与收入统计</h2>
        </div>
        <UsageChart data={usageSeries} />
      </section>
    </div>
  );
}

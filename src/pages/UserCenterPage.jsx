import { Copy, Gift, KeyRound, RefreshCw, Shield, UserRound } from 'lucide-react';
import { useEffect, useMemo, useState } from 'react';
import { MetricCard } from '../components/MetricCard.jsx';
import { SectionHeader } from '../components/SectionHeader.jsx';
import { UsageChart } from '../components/UsageChart.jsx';
import { usageSeries } from '../data/mockData.js';
import { fetchUserProfile, fetchUserUsage } from '../services/api.js';

const apiKeys = [
  { name: 'Production', key: 'sk-live-aurora-••••••••9128', quota: '82%', status: 'active' },
  { name: 'Staging', key: 'sk-test-aurora-••••••••4417', quota: '24%', status: 'active' },
  { name: 'Partner', key: 'sk-ref-aurora-••••••••09AF', quota: '61%', status: 'limited' },
];

const bills = [
  { id: 'inv_2381', plan: 'Scale', amount: '$99.00', tokens: '34.8M', date: '2026-06-03' },
  { id: 'inv_2355', plan: 'Starter', amount: '$19.00', tokens: '8.1M', date: '2026-05-27' },
  { id: 'inv_2310', plan: 'USDT Top-up', amount: '120 USDT', tokens: '96M', date: '2026-05-18' },
];

export function UserCenterPage() {
  const [profile, setProfile] = useState(null);
  const [usage, setUsage] = useState(null);

  useEffect(() => {
    let active = true;
    Promise.allSettled([fetchUserProfile(), fetchUserUsage()]).then(([profileResult, usageResult]) => {
      if (!active) return;
      if (profileResult.status === 'fulfilled') setProfile(profileResult.value);
      if (usageResult.status === 'fulfilled') setUsage(usageResult.value);
    });
    return () => {
      active = false;
    };
  }, []);

  const chartData = useMemo(() => {
    if (!usage?.series?.length) return usageSeries;

    const days = new Map();
    usage.series.forEach((point) => {
      const label = new Date(point.timestamp * 1000).toLocaleDateString(undefined, {
        month: 'short',
        day: 'numeric',
      });
      days.set(label, (days.get(label) || 0) + (point.tokens || 0));
    });
    return Array.from(days, ([label, tokens]) => ({ label, tokens }));
  }, [usage]);

  const displayName = profile?.display_name || profile?.username || 'Lin API Studio';
  const email = profile?.email || 'team@aurora.example';
  const balance = usage?.balance_usd ?? profile?.balance_usd;
  const used = usage?.used_usd ?? profile?.used_usd;

  return (
    <div className="space-y-8">
      <SectionHeader
        eyebrow="Account"
        title="用户中心"
        description="资料、API Key、Token 使用、消费记录和邀请返佣聚合到一个自助控制台。"
      />

      <div className="grid gap-4 md:grid-cols-3">
        <MetricCard
          label="Balance"
          value={balance == null ? '186.4M' : `$${balance.toFixed(2)}`}
          detail={used == null ? '本月已使用 43.2M Tokens' : `累计消费 $${used.toFixed(2)}`}
          accent="cyan"
        />
        <MetricCard label="Spend" value="$321.80" detail="较上月下降 12.4%" accent="violet" />
        <MetricCard label="Commission" value="$48.20" detail="邀请返佣待结算" accent="emerald" />
      </div>

      <div className="grid gap-5 lg:grid-cols-[360px_1fr]">
        <section className="glass rounded-2xl p-6">
          <div className="mb-6 flex items-center gap-4">
            <div className="grid size-14 place-items-center rounded-xl border border-cyan/25 bg-cyan/10">
              <UserRound className="size-7 text-cyan" />
            </div>
            <div>
              <h2 className="font-semibold text-white">{displayName}</h2>
              <p className="text-sm text-muted">{email}</p>
            </div>
          </div>
          <div className="space-y-3 text-sm">
            {[
              ['Plan', 'Scale'],
              ['Role', 'Owner'],
              ['Region', 'Singapore'],
              ['2FA', 'Enabled'],
            ].map(([label, value]) => (
              <p key={label} className="flex justify-between rounded-xl border border-line bg-white/[0.035] px-4 py-3 text-muted">
                <span>{label}</span>
                <span className="text-white">{value}</span>
              </p>
            ))}
          </div>
        </section>

        <section className="glass rounded-2xl p-6">
          <div className="mb-5 flex items-center justify-between">
            <div>
              <h2 className="font-semibold text-white">Token 统计</h2>
              <p className="text-sm text-muted">近 7 日请求消耗</p>
            </div>
            <RefreshCw className="size-4 text-muted" />
          </div>
          <UsageChart data={chartData} />
        </section>
      </div>

      <section className="glass rounded-2xl p-6">
        <div className="mb-5 flex items-center justify-between">
          <div>
            <h2 className="font-semibold text-white">API Key 管理</h2>
            <p className="text-sm text-muted">密钥权限、配额与状态</p>
          </div>
          <button className="inline-flex items-center gap-2 rounded-xl bg-white px-4 py-2 text-sm font-medium text-ink">
            <KeyRound className="size-4" />
            新建 Key
          </button>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full min-w-[720px] text-left text-sm">
            <thead className="text-xs uppercase tracking-[0.18em] text-muted">
              <tr className="border-b border-line">
                <th className="py-3">Name</th>
                <th>Key</th>
                <th>Quota</th>
                <th>Status</th>
                <th className="text-right">Action</th>
              </tr>
            </thead>
            <tbody>
              {apiKeys.map((item) => (
                <tr key={item.name} className="border-b border-line/70">
                  <td className="py-4 text-white">{item.name}</td>
                  <td className="font-mono text-muted">{item.key}</td>
                  <td className="text-white">{item.quota}</td>
                  <td>
                    <span className="rounded-full border border-emerald/25 bg-emerald/10 px-2 py-1 text-xs text-emerald">{item.status}</span>
                  </td>
                  <td className="text-right">
                    <button className="inline-grid size-8 place-items-center rounded-lg border border-line text-muted hover:text-white">
                      <Copy className="size-4" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <div className="grid gap-5 lg:grid-cols-[1fr_340px]">
        <section className="glass rounded-2xl p-6">
          <h2 className="mb-4 font-semibold text-white">消费记录</h2>
          <div className="space-y-3">
            {bills.map((bill) => (
              <div key={bill.id} className="grid gap-3 rounded-xl border border-line bg-white/[0.035] p-4 text-sm sm:grid-cols-5">
                <span className="font-mono text-muted">{bill.id}</span>
                <span className="text-white">{bill.plan}</span>
                <span className="text-muted">{bill.tokens}</span>
                <span className="text-white">{bill.amount}</span>
                <span className="text-muted sm:text-right">{bill.date}</span>
              </div>
            ))}
          </div>
        </section>

        <section className="glass rounded-2xl p-6">
          <Gift className="mb-4 size-6 text-emerald" />
          <h2 className="font-semibold text-white">邀请返佣</h2>
          <p className="mt-2 text-sm leading-6 text-muted">邀请码 AURORA-9X2K，每笔有效充值返佣 8%，支持后台审核结算。</p>
          <div className="mt-5 rounded-xl border border-line bg-black/20 p-4">
            <p className="text-xs text-muted">Referral URL</p>
            <p className="mt-2 break-all font-mono text-xs text-cyan">https://aurora.example/r/AURORA-9X2K</p>
          </div>
          <Shield className="mt-5 size-5 text-cyan" />
        </section>
      </div>
    </div>
  );
}

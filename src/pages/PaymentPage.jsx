import { BadgeDollarSign, Bitcoin, Check, CreditCard, Wallet } from 'lucide-react';
import { SectionHeader } from '../components/SectionHeader.jsx';
import { plans } from '../data/mockData.js';

export function PaymentPage() {
  return (
    <div className="space-y-8">
      <SectionHeader
        eyebrow="Billing"
        title="支付中心"
        description="支持 Stripe、USDT TRC20 与套餐购买，适配充值、订阅和企业账单。"
      />

      <div className="grid gap-5 lg:grid-cols-3">
        {plans.map((plan) => (
          <section
            key={plan.name}
            className={`glass rounded-2xl p-6 ${plan.featured ? 'gradient-border border-cyan/30' : ''}`}
          >
            <div className="mb-6 flex items-center justify-between">
              <h2 className="text-xl font-semibold text-white">{plan.name}</h2>
              {plan.featured ? <span className="rounded-full bg-cyan px-2 py-1 text-xs text-ink">Popular</span> : null}
            </div>
            <p className="text-4xl font-semibold text-white">{plan.price}</p>
            <p className="mt-2 text-sm text-muted">{plan.credits}</p>
            <div className="my-6 h-px bg-line" />
            <div className="space-y-3">
              {plan.features.map((feature) => (
                <p key={feature} className="flex items-center gap-3 text-sm text-muted">
                  <Check className="size-4 text-emerald" />
                  {feature}
                </p>
              ))}
            </div>
            <button className={`mt-7 w-full rounded-xl px-4 py-3 text-sm font-semibold ${plan.featured ? 'bg-cyan text-ink' : 'border border-line bg-white/[0.05] text-white'}`}>
              购买套餐
            </button>
          </section>
        ))}
      </div>

      <div className="grid gap-5 lg:grid-cols-[1fr_420px]">
        <section className="glass rounded-2xl p-6">
          <h2 className="mb-5 font-semibold text-white">支付方式</h2>
          <div className="grid gap-4 md:grid-cols-2">
            <div className="rounded-xl border border-line bg-white/[0.035] p-5">
              <CreditCard className="mb-4 size-6 text-cyan" />
              <h3 className="font-semibold text-white">Stripe</h3>
              <p className="mt-2 text-sm leading-6 text-muted">支持 Visa、Mastercard、Apple Pay、订阅扣费和账单回调。</p>
            </div>
            <div className="rounded-xl border border-line bg-white/[0.035] p-5">
              <Bitcoin className="mb-4 size-6 text-emerald" />
              <h3 className="font-semibold text-white">USDT TRC20</h3>
              <p className="mt-2 text-sm leading-6 text-muted">链上充值订单、地址展示、到账确认与余额自动入账。</p>
            </div>
          </div>
        </section>

        <section className="glass rounded-2xl p-6">
          <Wallet className="mb-4 size-7 text-violet" />
          <h2 className="font-semibold text-white">充值订单</h2>
          <p className="mt-2 text-sm leading-6 text-muted">创建订单后可调用后端支付会话或展示 TRC20 收款地址。</p>
          <div className="mt-5 rounded-xl border border-line bg-black/25 p-4">
            <p className="text-xs uppercase tracking-[0.2em] text-muted">TRC20 Address</p>
            <p className="mt-3 break-all font-mono text-xs text-cyan">TQ9yN7u9Fqv4e3ZkAuroraGatewayX8</p>
          </div>
          <button className="mt-5 inline-flex w-full items-center justify-center gap-2 rounded-xl bg-white px-4 py-3 text-sm font-semibold text-ink">
            <BadgeDollarSign className="size-4" />
            创建支付会话
          </button>
        </section>
      </div>
    </div>
  );
}

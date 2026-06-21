export function MetricCard({ label, value, detail, accent = 'cyan' }) {
  const accentClass = {
    cyan: 'from-cyan/40 to-cyan/5 text-cyan',
    violet: 'from-violet/40 to-violet/5 text-violet',
    emerald: 'from-emerald/40 to-emerald/5 text-emerald',
  }[accent];

  return (
    <div className="glass rounded-xl p-5">
      <div className={`mb-4 h-1.5 w-14 rounded-full bg-gradient-to-r ${accentClass}`} />
      <p className="text-xs uppercase tracking-[0.22em] text-muted">{label}</p>
      <p className="mt-3 text-2xl font-semibold text-white">{value}</p>
      <p className="mt-2 text-sm text-muted">{detail}</p>
    </div>
  );
}

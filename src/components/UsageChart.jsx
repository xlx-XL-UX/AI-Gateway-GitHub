export function UsageChart({ data }) {
  const max = Math.max(...data.map((item) => item.tokens));

  return (
    <div className="flex h-48 items-end gap-3">
      {data.map((item) => (
        <div key={item.label} className="flex flex-1 flex-col items-center gap-3">
          <div className="flex h-36 w-full items-end rounded-lg bg-white/[0.035] p-1">
            <div
              className="w-full rounded-md bg-gradient-to-t from-cyan/30 via-cyan/60 to-white shadow-glow transition-all"
              style={{ height: `${(item.tokens / max) * 100}%` }}
            />
          </div>
          <span className="text-xs text-muted">{item.label}</span>
        </div>
      ))}
    </div>
  );
}

export function SectionHeader({ eyebrow, title, description }) {
  return (
    <div className="mb-7 max-w-2xl">
      <p className="text-xs uppercase tracking-[0.28em] text-cyan">{eyebrow}</p>
      <h2 className="mt-3 text-2xl font-semibold text-white sm:text-3xl">{title}</h2>
      {description ? <p className="mt-3 text-sm leading-6 text-muted">{description}</p> : null}
    </div>
  );
}

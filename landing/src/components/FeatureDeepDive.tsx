'use client';

const CARDS = [
  {
    title: 'Dependency validation & warnings',
    benefit: 'Catch broken links and circular deps before you render.',
    visual: (
      <div className="rounded-lg border border-base-200 bg-base-50 p-4 font-mono text-[13px] text-base-700 text-center">
        <div className="text-base-400"># tasks</div>
        <div>- [ ] A | 2025-01-01 to 01-05 | <span className="text-accent-500">depends: 1</span></div>
        <div>- [ ] B | 2025-01-06 to 01-10 | <span className="text-accent-500">depends: 2</span></div>
        <div className="mt-2 text-accent-500">⚠ circular or missing refs</div>
      </div>
    ),
  },
  {
    title: 'Status colors',
    benefit: 'Pending, in progress, overdue, and done at a glance.',
    visual: (
      <div className="flex flex-wrap items-center justify-center gap-4">
        {[
          { label: 'Pending', color: 'bg-blue-400' },
          { label: 'In progress', color: 'bg-amber-500' },
          { label: 'Overdue', color: 'bg-red-500' },
          { label: 'Done', color: 'bg-emerald-500' },
        ].map(({ label, color }) => (
          <div key={label} className="flex flex-col items-center gap-2">
            <span className={`h-3 w-10 rounded-md ${color}`} aria-hidden />
            <span className="font-mono text-[11px] uppercase text-base-400">{label}</span>
          </div>
        ))}
      </div>
    ),
  },
  {
    title: 'Flexible date parsing',
    benefit: 'ISO, US, or European formats. All work.',
    visual: (
      <div className="rounded-lg border border-base-200 bg-base-50 p-4 font-mono text-[13px] text-base-700 space-y-1.5 text-left">
        <div>2025-01-28 to 02-05</div>
        <div>1/28/2025 to 2/5/2025</div>
        <div>28.01.2025 to 05.02.2025</div>
      </div>
    ),
  },
  {
    title: 'Assignees & sections',
    benefit: 'Owners and headings right in the markdown.',
    visual: (
      <div className="rounded-lg border border-base-200 bg-base-50 p-4 font-mono text-[13px] text-base-700 text-left">
        <div className="text-base-400">## Sprint 1</div>
        <div>- [ ] Ship feature | <span className="text-accent-500">@alice</span></div>
        <div>- [ ] Review PRs | <span className="text-accent-500">@bob</span></div>
      </div>
    ),
  },
  {
    title: 'CI/CD compatibility',
    benefit: 'Single command, no GUI. Fits any pipeline.',
    visual: (
      <div className="rounded-lg border border-base-200 bg-base-800 p-4 font-mono text-[13px] text-base-200 text-center">
        <span className="text-base-400">$</span> ganttdown plan.md &gt; chart.svg
      </div>
    ),
  },
];

export default function FeatureDeepDive() {
  return (
    <section id="features" className="mx-auto w-full max-w-7xl px-4 lg:px-9 py-16 lg:py-24 bg-base-50/50">
      <div className="flex flex-col items-center text-center mb-12 lg:mb-16">
        <h2 className="font-sans text-[28px] leading-[100%] tracking-tightest lg:text-[40px] text-base-900 mb-4">
          Features
        </h2>
        <p className="font-sans text-[14px] leading-[150%] tracking-tight lg:text-[16px] text-base-400 max-w-xl">
          Everything you need to plan and ship. Dependencies, statuses, dates, and assignees that just work.
        </p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8 lg:gap-10">
        {CARDS.map((card, index) => (
          <div
            key={index}
            className="group flex flex-col rounded-xl border border-base-200 bg-white p-6 lg:p-8 shadow-sm hover:border-accent-300 hover:shadow-md transition-all duration-200"
          >
            <h3 className="font-sans font-medium text-[17px] leading-[120%] tracking-tight text-base-900 mb-2">
              {card.title}
            </h3>
            <p className="font-sans text-[14px] leading-[150%] tracking-tight text-base-400 mb-6">
              {card.benefit}
            </p>
            <div className="flex items-center justify-center h-[140px]">
              {card.visual}
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}

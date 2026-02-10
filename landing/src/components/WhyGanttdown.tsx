'use client';

import {
  FiFileText,
  FiZap,
  FiPackage,
  FiGitBranch,
  FiImage,
} from 'react-icons/fi';

const BULLETS = [
  {
    icon: FiFileText,
    title: 'Markdown-first',
    copy: 'Version-controlled, diffable, reviewable.',
  },
  {
    icon: FiZap,
    title: 'Automation-ready',
    copy: 'Perfect for CI/CD and scripts.',
  },
  {
    icon: FiPackage,
    title: 'Fast & lightweight',
    copy: 'Single binary, no dependencies.',
  },
  {
    icon: FiGitBranch,
    title: 'Dependency-aware',
    copy: 'Validation, warnings, and arrows.',
  },
  {
    icon: FiImage,
    title: 'Presentation-ready SVGs',
    copy: 'Embed anywhere.',
  },
];

export default function WhyGanttdown() {
  return (
    <section className="mx-auto w-full max-w-7xl px-4 lg:px-9 py-16 lg:py-24">
      <div className="flex flex-col items-center text-center mb-12 lg:mb-16">
        <h2 className="font-sans text-[28px] leading-[100%] tracking-tightest lg:text-[40px] text-base-900 mb-4">
          Why Ganttdown
        </h2>
        <p className="font-sans text-[14px] leading-[150%] tracking-tight lg:text-[16px] text-base-400 max-w-xl">
          Built for how you already work
        </p>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 lg:gap-8">
        {BULLETS.map((item, index) => {
          const Icon = item.icon;
          return (
            <div
              key={index}
              className="group flex items-start gap-4 p-5 rounded-lg bg-base-50 border border-base-200 hover:border-accent-300 transition-colors duration-200"
            >
              <div className="flex-shrink-0 flex h-10 w-10 items-center justify-center rounded-lg bg-base-100 text-accent-300 group-hover:bg-accent-300 group-hover:text-base-50 transition-colors duration-200">
                <Icon className="h-5 w-5" />
              </div>
              <div className="min-w-0 pt-0.5">
                <h3 className="font-sans font-medium text-[15px] leading-[120%] tracking-tight text-base-900 mb-1">
                  {item.title}
                </h3>
                <p className="font-sans text-[13px] leading-[150%] tracking-tight text-base-400">
                  {item.copy}
                </p>
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
}

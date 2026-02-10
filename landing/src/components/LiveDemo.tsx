'use client';

import { useState } from 'react';
import { IconType } from 'react-icons';
import {
  FiCode,
  FiRefreshCw,
  FiTarget,
  FiServer,
} from 'react-icons/fi';
import CodeSnippet from './ui/CodeSnippet';

interface Story {
  id: string;
  icon: IconType;
  title: string;
  audience: string;
  story: string;
  outcome: string;
  markdownFile: string;
  svgFile: string;
}

const STORIES: Story[] = [
  {
    id: 'simple-project',
    icon: FiCode,
    title: 'Sprint Planning for Dev Teams',
    audience: 'Dev Teams & PMs',
    story: 'See blockers before they happen. Update a checkbox, regenerate, share instantly.',
    outcome: 'Ship on time with visible dependencies',
    markdownFile: '/examples/simple-project.md',
    svgFile: '/examples/simple-project.svg',
  },
  {
    id: 'team-sprint',
    icon: FiRefreshCw,
    title: 'Agile Sprint Coordination',
    audience: 'Scrum Masters & Eng Leads',
    story: 'Parallel tracks, clear ownership, one glance. No more "who\'s blocked on what?" standups.',
    outcome: 'Standups that actually stay on track',
    markdownFile: '/examples/team-sprint.md',
    svgFile: '/examples/team-sprint.svg',
  },
  {
    id: 'product-launch',
    icon: FiTarget,
    title: 'Cross-Team Product Launches',
    audience: 'Product Managers & Launch Leads',
    story: 'Align design, engineering, QA, and rollout in one living document. Update the markdown, regenerate the chart.',
    outcome: 'No phase slips through the cracks',
    markdownFile: '/examples/product-launch.md',
    svgFile: '/examples/product-launch.svg',
  },
  {
    id: 'api-migration',
    icon: FiServer,
    title: 'Technical Migration Planning',
    audience: 'Platform Teams & Backend Engineers',
    story: 'Map versioning, SDK updates, and sunset timelines. One file drives the entire migration roadmap.',
    outcome: 'Zero-surprise deprecation schedules',
    markdownFile: '/examples/api-migration.md',
    svgFile: '/examples/api-migration.svg',
  },
];

export default function LiveDemo() {
  const [selectedId, setSelectedId] = useState('simple-project');

  const current = STORIES.find((s) => s.id === selectedId) || STORIES[0];
  const CurrentIcon = current.icon;

  return (
    <section id="examples" className="mx-auto w-full max-w-7xl px-4 lg:px-9 py-20 lg:py-32">
      {/* Section heading */}
      <div className="flex flex-col items-center text-center mb-16">
        <h2 className="font-sans text-[32px] leading-[100%] tracking-tightest lg:text-[48px] text-base-900 mb-6">
          Built for your workflow
        </h2>
        <p className="font-sans text-[14px] leading-[150%] tracking-tight lg:text-[16px] text-base-400 max-w-2xl">
          Real teams, real outcomes. Pick your story.
        </p>
      </div>

      {/* Story cards as selector */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 lg:gap-5 mb-14">
        {STORIES.map((story) => {
          const Icon = story.icon;
          const isActive = selectedId === story.id;
          return (
            <button
              key={story.id}
              onClick={() => setSelectedId(story.id)}
              className={`group relative flex flex-col items-start text-left p-5 rounded-xl border transition-all duration-200 cursor-pointer ${
                isActive
                  ? 'border-accent-300 bg-white shadow-md ring-1 ring-accent-300/20'
                  : 'border-base-200 bg-base-50 hover:border-base-300 hover:shadow-sm'
              }`}
            >
              {/* Icon */}
              <div
                className={`flex h-9 w-9 items-center justify-center rounded-lg mb-3 transition-colors duration-200 ${
                  isActive
                    ? 'bg-accent-300 text-white'
                    : 'bg-base-100 text-base-400 group-hover:text-accent-300'
                }`}
              >
                <Icon className="h-[18px] w-[18px]" />
              </div>

              {/* Title */}
              <h3
                className={`font-sans font-medium text-[15px] leading-[130%] tracking-tight mb-1.5 transition-colors duration-200 ${
                  isActive ? 'text-base-900' : 'text-base-700'
                }`}
              >
                {story.title}
              </h3>

              {/* Audience pill */}
              <span
                className={`inline-block font-mono text-[11px] leading-[100%] tracking-tight uppercase px-2 py-1 rounded-full mb-3 transition-colors duration-200 ${
                  isActive
                    ? 'bg-accent-300/10 text-accent-300'
                    : 'bg-base-100 text-base-400'
                }`}
              >
                {story.audience}
              </span>

              {/* Story */}
              <p className="font-sans text-[13px] leading-[160%] tracking-tight text-base-400">
                {story.story}
              </p>
            </button>
          );
        })}
      </div>

      {/* Outcome highlight for selected story */}
      <div className="flex items-center justify-center gap-3 mb-10">
        <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-accent-300/10 text-accent-300">
          <CurrentIcon className="h-4 w-4" />
        </div>
        <p className="font-sans text-[15px] leading-[150%] tracking-tight text-base-900">
          <span className="font-medium">{current.title}:</span>{' '}
          <span className="text-accent-500">{current.outcome}</span>
        </p>
      </div>

      {/* Side-by-side comparison: Input → Output */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        {/* Markdown side */}
        <div className="relative">
          <div className="flex items-center gap-2 mb-4">
            <span className="font-mono text-[11px] leading-[100%] tracking-tight uppercase px-2 py-1 rounded-full bg-base-100 text-base-400">
              Input
            </span>
            <h3 className="font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-900">
              Markdown
            </h3>
          </div>

          <div className="border border-base-200 bg-base-50 h-[600px] overflow-hidden rounded-lg">
            <iframe
              src={current.markdownFile}
              className="w-full h-full"
              style={{
                background: 'white',
                padding: '1rem',
                fontFamily: 'monospace',
              }}
            />
          </div>
        </div>

        {/* SVG output side */}
        <div className="relative">
          <div className="flex items-center gap-2 mb-4">
            <span className="font-mono text-[11px] leading-[100%] tracking-tight uppercase px-2 py-1 rounded-full bg-accent-300/10 text-accent-300">
              Output
            </span>
            <h3 className="font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-900">
              SVG
            </h3>
          </div>

          <div className="border border-base-200 bg-base-50 h-[600px] overflow-x-auto overflow-y-hidden rounded-lg">
            <img
              src={current.svgFile}
              alt={`Generated Gantt chart for ${current.title}`}
              className="h-full max-w-none p-4"
            />
          </div>
        </div>
      </div>

      {/* Command example */}
      <div className="mt-12 text-center">
        <p className="font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-400 mb-4">
          Generated with:
        </p>
        <div className="inline-block">
          <CodeSnippet code={`ganttdown ${current.id}.md > ${current.id}.svg`} showCopy={false} />
        </div>
      </div>
    </section>
  );
}

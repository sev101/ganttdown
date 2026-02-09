'use client';

import { useState } from 'react';
import CodeSnippet from './ui/CodeSnippet';

interface Example {
  id: string;
  title: string;
  description: string;
  markdownFile: string;
  svgFile: string;
}

export default function LiveDemo() {
  const [selectedExample, setSelectedExample] = useState('simple-project');

  const examples: Example[] = [
    {
      id: 'simple-project',
      title: 'Website Launch',
      description: 'A small team project with clear dependencies',
      markdownFile: '/examples/simple-project.md',
      svgFile: '/examples/simple-project.svg'
    },
    {
      id: 'team-sprint',
      title: 'Team Sprint',
      description: 'Agile sprint with parallel development tracks',
      markdownFile: '/examples/team-sprint.md',
      svgFile: '/examples/team-sprint.svg'
    },
    {
      id: 'product-launch',
      title: 'Product Launch',
      description: 'Cross-functional release with design, engineering, QA, and rollout phases',
      markdownFile: '/examples/product-launch.md',
      svgFile: '/examples/product-launch.svg'
    },
    {
      id: 'api-migration',
      title: 'API Migration',
      description: 'Backend migration from REST v1 to v2 with versioning, SDK updates, and sunset plan',
      markdownFile: '/examples/api-migration.md',
      svgFile: '/examples/api-migration.svg'
    }
  ];

  const currentExample = examples.find(ex => ex.id === selectedExample) || examples[0];

  return (
    <section id="examples" className="mx-auto w-full max-w-7xl px-4 lg:px-9 py-20 lg:py-32">
      <div className="flex flex-col items-center text-center mb-16">
        <h2 className="font-sans text-[32px] leading-[100%] tracking-tightest lg:text-[48px] text-base-900 mb-6">
          Use cases
        </h2>
        <p className="font-sans text-[14px] leading-[150%] tracking-tight lg:text-[16px] text-base-400 max-w-2xl">
          See how Markdown transforms into beautiful Gantt charts
        </p>
      </div>

      {/* Example Selector - Tab style with bottom border indicator */}
      <div className="flex justify-center mb-12">
        <div className="inline-flex gap-0 border-b border-base-200 max-w-full overflow-x-auto overflow-y-hidden whitespace-nowrap">
          {examples.map((example) => (
            <button
              key={example.id}
              onClick={() => setSelectedExample(example.id)}
              className={`px-3 sm:px-6 py-3 font-mono text-[13px] leading-[100%] tracking-tight uppercase transition-all duration-200 border-b-2 -mb-px shrink-0 ${
                selectedExample === example.id
                  ? 'border-accent-300 text-accent-300 font-medium'
                  : 'border-transparent text-base-400 hover:text-base-900'
              }`}
            >
              {example.title}
            </button>
          ))}
        </div>
      </div>

      {/* Current Example Description */}
      <div className="text-center mb-8">
        <p className="font-sans text-[14px] leading-[150%] tracking-tight text-base-400">
          {currentExample.description}
        </p>
      </div>

      {/* Side-by-side comparison */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        {/* Markdown side */}
        <div className="relative">
          <div className="flex items-center mb-4">
            <h3 className="font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-900">
              Markdown Input
            </h3>
          </div>
          
          <div className="border border-base-200 bg-base-50 h-[600px] overflow-hidden">
            <iframe
              src={currentExample.markdownFile}
              className="w-full h-full"
              style={{ 
                background: 'white',
                padding: '1rem',
                fontFamily: 'monospace'
              }}
            />
          </div>
        </div>

        {/* SVG output side */}
        <div className="relative">
          <div className="flex items-center mb-4">
            <h3 className="font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-900">
              SVG Output
            </h3>
          </div>
          
          <div className="border border-base-200 bg-base-50 h-[600px] overflow-x-auto overflow-y-hidden">
            <img
              src={currentExample.svgFile}
              alt={`Generated Gantt chart for ${currentExample.title}`}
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
          <CodeSnippet code={`ganttdown ${currentExample.id}.md > ${currentExample.id}.svg`} showCopy={false} />
        </div>
      </div>
    </section>
  );
}

'use client';

import { useState } from 'react';
import { FiCopy, FiCheck } from 'react-icons/fi';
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
  const [copiedMd, setCopiedMd] = useState(false);
  const [copiedSvg, setCopiedSvg] = useState(false);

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
    }
  ];

  const currentExample = examples.find(ex => ex.id === selectedExample) || examples[0];

  const handleCopyMarkdown = async () => {
    try {
      const response = await fetch(currentExample.markdownFile);
      const text = await response.text();
      await navigator.clipboard.writeText(text);
      setCopiedMd(true);
      setTimeout(() => setCopiedMd(false), 2000);
    } catch (err) {
      console.error('Failed to copy markdown:', err);
    }
  };

  const handleCopySvg = async () => {
    try {
      const response = await fetch(currentExample.svgFile);
      const text = await response.text();
      await navigator.clipboard.writeText(text);
      setCopiedSvg(true);
      setTimeout(() => setCopiedSvg(false), 2000);
    } catch (err) {
      console.error('Failed to copy SVG:', err);
    }
  };

  return (
    <section id="examples" className="mx-auto w-full max-w-7xl px-4 lg:px-9 py-20 lg:py-32">
      <div className="flex flex-col items-center text-center mb-16">
        <h2 className="font-mono text-[28px] leading-[100%] tracking-tightest lg:text-4xl text-base-900 mb-6">
          Live example
        </h2>
        <p className="font-mono text-[16px] leading-[120%] tracking-tightest lg:text-[18px] text-base-400 max-w-2xl">
          See how Markdown transforms into beautiful Gantt charts
        </p>
      </div>

      {/* Example Selector */}
      <div className="flex justify-center mb-12">
        <div className="inline-flex rounded-lg border border-base-200 bg-base-50 p-1">
          {examples.map((example) => (
            <button
              key={example.id}
              onClick={() => setSelectedExample(example.id)}
              className={`px-4 py-2 rounded-md font-mono text-[12px] leading-[100%] tracking-tight uppercase transition-all duration-200 ${
                selectedExample === example.id
                  ? 'bg-accent-300 text-base-50'
                  : 'text-base-400 hover:text-accent-300'
              }`}
            >
              {example.title}
            </button>
          ))}
        </div>
      </div>

      {/* Current Example Description */}
      <div className="text-center mb-8">
        <p className="font-mono text-[14px] leading-[120%] tracking-tightest text-base-500">
          {currentExample.description}
        </p>
      </div>

      {/* Side-by-side comparison */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        {/* Markdown side */}
        <div className="relative">
          <div className="flex items-center justify-between mb-4">
            <h3 className="font-mono text-[14px] leading-[100%] tracking-tight uppercase text-base-900">
              Markdown Input
            </h3>
            <button
              onClick={handleCopyMarkdown}
              className="flex items-center gap-2 rounded px-3 py-1 text-xs font-mono text-base-400 border border-base-200 hover:bg-base-100 hover:text-accent-300 transition-colors duration-200"
            >
              {copiedMd ? (
                <>
                  <FiCheck className="h-3 w-3" />
                  Copied
                </>
              ) : (
                <>
                  <FiCopy className="h-3 w-3" />
                  Copy
                </>
              )}
            </button>
          </div>
          
          <div className="rounded-lg border border-base-200 bg-base-50 h-[600px] overflow-hidden">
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
          <div className="flex items-center justify-between mb-4">
            <h3 className="font-mono text-[14px] leading-[100%] tracking-tight uppercase text-base-900">
              SVG Output
            </h3>
            <button
              onClick={handleCopySvg}
              className="flex items-center gap-2 rounded px-3 py-1 text-xs font-mono text-base-400 border border-base-200 hover:bg-base-100 hover:text-accent-300 transition-colors duration-200"
            >
              {copiedSvg ? (
                <>
                  <FiCheck className="h-3 w-3" />
                  Copied
                </>
              ) : (
                <>
                  <FiCopy className="h-3 w-3" />
                  Copy
                </>
              )}
            </button>
          </div>
          
          <div className="rounded-lg border border-base-200 bg-base-50 h-[600px] overflow-hidden">
            <iframe
              src={currentExample.svgFile}
              className="w-full h-full"
              style={{ background: 'white' }}
            />
          </div>
        </div>
      </div>

      {/* Command example */}
      <div className="mt-12 text-center">
        <p className="font-mono text-[12px] leading-[100%] tracking-tight uppercase text-base-400 mb-4">
          Generated with:
        </p>
        <div className="inline-block">
          <CodeSnippet code={`ganttdown ${currentExample.id}.md > ${currentExample.id}.svg`} />
        </div>
      </div>
    </section>
  );
}
'use client';

import { useState, useEffect } from 'react';
import Button from './ui/Button';
import CodeSnippet from './ui/CodeSnippet';

const ROTATING_PHRASES = [
  'for developers',
  'for teams',
  'for CI pipelines',
  'for project managers',
  'for product managers',
];

const INSTALL_TABS = [
  { label: 'macOS / Linux', value: 'unix' },
  { label: 'Windows', value: 'windows' },
];

const INSTALL_COMMANDS: Record<string, string> = {
  unix: "curl -sSL \n  https://raw.githubusercontent.com/sev101/ganttdown/main/scripts/install.sh | bash",
  windows: "powershell -c \"irm \n  https://raw.githubusercontent.com/sev101/ganttdown/main/scripts/install.ps1 | iex\"",
};

export default function Hero() {
  const [phraseIndex, setPhraseIndex] = useState(0);
  const [activeTab, setActiveTab] = useState('unix');

  useEffect(() => {
    const interval = setInterval(() => {
      setPhraseIndex((prev) => (prev + 1) % ROTATING_PHRASES.length);
    }, 1500);
    return () => clearInterval(interval);
  }, []);

  return (
    <section className="relative mx-auto w-full bg-transparent px-4 first:mt-4 lg:mt-12 lg:px-9 lg:min-h-[420px]">
      <div className="mx-auto max-w-7xl px-4 w-full">
        <div className="grid grid-cols-12 gap-6 mt-4 lg:mt-8">
          {/* Left side - Text Content (centered on mobile) */}
          <div className="col-span-12 lg:col-span-7 flex flex-col items-center lg:items-start justify-center text-center lg:text-left">
            <div className="flex flex-col gap-y-6 lg:gap-y-8">
              <div className="inline-flex items-center gap-3 pt-4">
                <div className="size-2 transform-gpu rounded-full border border-accent-300 bg-accent-300"></div>
                <p className="whitespace-nowrap font-mono text-[13px] leading-[100%] tracking-tight uppercase text-accent-300">
                  {ROTATING_PHRASES[phraseIndex]}
                </p>
              </div>

              <h1 className="font-sans font-normal text-[48px] leading-[100%] tracking-tightest lg:text-[72px] text-base-900">
                Gantt charts<br/>from Markdown
              </h1>

              <div className="flex flex-col gap-y-4 lg:max-w-[600px] lg:gap-y-5">
                <p className="font-sans text-[14px] leading-[160%] tracking-tight lg:text-[16px] text-base-400">
                  A lightweight CLI tool that generates beautiful Gantt charts from GitHub-Flavored Markdown task lists.
                </p>
                <p className="font-sans text-[14px] leading-[160%] tracking-tight lg:text-[16px] text-base-400">
                  Fast, simple, and developer-friendly. Transform your project planning into visual timelines in seconds.
                </p>
              </div>

              <div className="lg:max-w-[600px]">
                <Button size="lg" href="#examples" className="group">
                  View Examples <span className="ml-2 size-[13px] transition-transform duration-200 group-hover:rotate-45">&rarr;</span>
                </Button>
              </div>
            </div>
          </div>

          {/* Right side - Install Command (wider to wrap) */}
          <div className="col-span-12 lg:col-span-5 flex items-center justify-center lg:justify-start">
            <div className="w-full max-w-md lg:max-w-lg">
              <div className="flex flex-col gap-y-2">
                <p className="font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-400">One-line install:</p>
                <CodeSnippet
                  code={INSTALL_COMMANDS[activeTab]}
                  tabs={INSTALL_TABS}
                  activeTab={activeTab}
                  onTabChange={setActiveTab}
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

'use client';

import { useState } from 'react';
import { FiCopy, FiCheck } from 'react-icons/fi';

interface Tab {
  label: string;
  value: string;
}

interface CodeSnippetProps {
  code: string;
  language?: string;
  showLineNumbers?: boolean;
  maxLines?: number;
  showCopy?: boolean;
  tabs?: Tab[];
  activeTab?: string;
  onTabChange?: (value: string) => void;
}

export default function CodeSnippet({ 
  code, 
  language = 'bash', 
  showLineNumbers = false,
  maxLines,
  showCopy = true,
  tabs,
  activeTab,
  onTabChange,
}: CodeSnippetProps) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(code);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch (err) {
      console.error('Failed to copy text: ', err);
    }
  };

  const displayCode = maxLines ? code.split('\n').slice(0, maxLines).join('\n') : code;
  const lines = displayCode.split('\n');

  return (
    <div className="group relative overflow-hidden border border-base-200 bg-base-900">
      <div className="relative flex items-center justify-between border-b border-base-700 px-3 py-2 bg-base-800">
        {tabs && tabs.length > 0 ? (
          <div className="flex items-center gap-1">
            {tabs.map((tab) => (
              <button
                key={tab.value}
                onClick={() => onTabChange?.(tab.value)}
                className={`font-mono text-[12px] uppercase tracking-tight px-2.5 py-1 transition-colors duration-150 ${
                  activeTab === tab.value
                    ? 'text-base-50 border border-base-500'
                    : 'text-base-400 border border-transparent hover:text-base-200'
                }`}
              >
                {tab.label}
              </button>
            ))}
          </div>
        ) : (
          <span className="font-mono text-[12px] uppercase tracking-tight text-base-400">Terminal</span>
        )}
        {showCopy && (
          <button
            onClick={handleCopy}
            className="flex items-center gap-2 px-2 py-1 text-[12px] font-mono text-base-400 transition-colors duration-200 hover:text-base-50"
            aria-label="Copy code"
          >
            {copied ? (
              <>
                <FiCheck className="h-3 w-3" />
                Copied!
              </>
            ) : (
              <>
                <FiCopy className="h-3 w-3" />
                Copy
              </>
            )}
          </button>
        )}
      </div>
      <div className="overflow-hidden p-3 lg:p-4">
        <pre className="text-[13px] lg:text-[14px] whitespace-pre-wrap break-words w-full font-mono" aria-label="code snippet">
          <code className={`language-${language} text-base-200`}> 
            {showLineNumbers ? (
              <div className="flex">
                <div className="mr-2 lg:mr-4 select-none text-base-500 flex-shrink-0 text-[13px] lg:text-[14px]">
                  {lines.map((_, i) => (
                    <div key={i}>{i + 1}</div>
                  ))}
                </div>
                <div className="whitespace-pre-wrap break-words w-full">{displayCode}</div>
              </div>
            ) : (
              <div className="whitespace-pre-wrap break-words w-full">{displayCode}</div>
            )}
          </code>
        </pre>
      </div>
    </div>
  );
}

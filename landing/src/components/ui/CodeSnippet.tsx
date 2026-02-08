'use client';

import { useState } from 'react';
import { FiCopy, FiCheck } from 'react-icons/fi';

interface CodeSnippetProps {
  code: string;
  language?: string;
  showLineNumbers?: boolean;
  maxLines?: number;
}

export default function CodeSnippet({ 
  code, 
  language = 'bash', 
  showLineNumbers = false,
  maxLines 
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
    <div className="group relative overflow-hidden rounded-lg border border-base-400 bg-base-900">
      <div className="relative flex items-center gap-3 border-b border-base-700 p-3 bg-base-800">
        <div className="flex gap-2">
          <div className="h-3 w-3 rounded-full bg-red-500"></div>
          <div className="h-3 w-3 rounded-full bg-yellow-500"></div>
          <div className="h-3 w-3 rounded-full bg-green-500"></div>
        </div>
        <button
          onClick={handleCopy}
          className="absolute right-3 top-3 flex items-center gap-2 rounded px-2 py-1 text-xs text-base-300 transition-colors duration-200 hover:bg-base-700 hover:text-base-50"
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
      </div>
      <div className="overflow-hidden p-3 lg:p-4">
        <pre className="text-xs lg:text-sm whitespace-pre-wrap break-words w-full" aria-label="code snippet">
          <code className={`language-${language} text-base-200`}> 
            {showLineNumbers ? (
              <div className="flex">
                <div className="mr-2 lg:mr-4 select-none text-base-500 flex-shrink-0 text-xs lg:text-sm">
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

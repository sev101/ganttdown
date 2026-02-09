'use client';

import { useState } from 'react';
import { FiGithub, FiMenu, FiX } from 'react-icons/fi';

export default function Navigation() {
  const [isMenuOpen, setIsMenuOpen] = useState(false);

  return (
    <>
      <header className="sticky inset-x-0 top-0 z-50 border-b border-base-200 bg-base-50/80 backdrop-blur-sm px-4 lg:px-9">
        <div className="mx-auto flex items-center justify-between py-5">
          {/* Logo */}
          <a 
            href="/" 
            className="font-sans text-[20px] font-medium leading-[100%] tracking-tightest text-base-900 hover:text-accent-300 transition-colors duration-200"
          >
            Ganttdown
          </a>

          {/* Desktop Navigation */}
          <nav className="hidden md:flex items-center gap-8">
            <a 
              href="#how-it-works" 
              className="font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors duration-200"
            >
              How it works
            </a>
            <a 
              href="#examples" 
              className="font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors duration-200"
            >
              Use cases
            </a>
            <a 
              href="https://github.com/sev101/ganttdown" 
              target="_blank" 
              rel="noopener noreferrer"
              className="flex items-center gap-2 font-mono text-[13px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors duration-200"
            >
              <FiGithub className="h-4 w-4" />
              GitHub
            </a>
          </nav>

          {/* Mobile Menu Button */}
          <button
            onClick={() => setIsMenuOpen(!isMenuOpen)}
            className="flex md:hidden items-center justify-center p-2 text-base-400 hover:text-accent-300 transition-colors duration-200"
            aria-label="Toggle mobile menu"
          >
            {isMenuOpen ? <FiX className="h-6 w-6" /> : <FiMenu className="h-6 w-6" />}
          </button>
        </div>

        {/* Mobile Menu */}
        {isMenuOpen && (
          <div className="md:hidden absolute inset-x-0 top-full bg-base-50 border-b border-base-200 shadow-lg">
            <nav className="flex flex-col gap-4 px-4 py-6">
              <a 
                href="#how-it-works"
                onClick={() => setIsMenuOpen(false)}
                className="font-mono text-[14px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors duration-200"
              >
                How it works
              </a>
              <a 
                href="#examples"
                onClick={() => setIsMenuOpen(false)}
                className="font-mono text-[14px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors duration-200"
              >
                Use cases
              </a>
              <a 
                href="https://github.com/sev101/ganttdown"
                target="_blank" 
                rel="noopener noreferrer"
                onClick={() => setIsMenuOpen(false)}
                className="flex items-center gap-2 font-mono text-[14px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors duration-200"
              >
                <FiGithub className="h-4 w-4" />
                GitHub
              </a>
            </nav>
          </div>
        )}
      </header>
    </>
  );
}

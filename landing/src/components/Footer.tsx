export default function Footer() {
  return (
    <footer className="border-t border-base-200 bg-base-50">
      <div className="mx-auto max-w-7xl px-4 py-8">
        <div className="flex flex-col md:flex-row justify-between items-center gap-4">
          <div className="flex items-center gap-4">
            <a 
              href="https://github.com/sev101/ganttdown" 
              target="_blank"
              rel="noopener noreferrer"
              className="font-mono text-[12px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors"
            >
              GitHub Repository
            </a>
            <span className="text-base-200">•</span>
            <span className="font-mono text-[12px] leading-[100%] tracking-tight text-base-400">
              MIT License
            </span>
          </div>
          
          <div className="flex items-center gap-4">
            <a 
              href="#how-it-works" 
              className="font-mono text-[12px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors"
            >
              How it Works
            </a>
            <a 
              href="#examples" 
              className="font-mono text-[12px] leading-[100%] tracking-tight uppercase text-base-400 hover:text-accent-300 transition-colors"
            >
              Examples
            </a>
          </div>
        </div>
      </div>
    </footer>
  );
}
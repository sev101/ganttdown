export default function Footer() {
  return (
    <footer className="border-t border-base-200 bg-base-50">
      <div className="mx-auto max-w-7xl px-4 lg:px-9 py-12">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
          {/* Resources */}
          <div className="flex flex-col gap-4">
            <h4 className="font-mono text-[12px] leading-[100%] tracking-tight uppercase text-base-400">
              Resources
            </h4>
            <div className="flex flex-col gap-3">
              <a 
                href="https://github.com/sev101/ganttdown" 
                target="_blank"
                rel="noopener noreferrer"
                className="font-sans text-[13px] leading-[100%] text-base-400 hover:text-accent-300 transition-colors duration-200"
              >
                GitHub
              </a>
              <a 
                href="https://github.com/sev101/ganttdown#readme" 
                target="_blank"
                rel="noopener noreferrer"
                className="font-sans text-[13px] leading-[100%] text-base-400 hover:text-accent-300 transition-colors duration-200"
              >
                Documentation
              </a>
            </div>
          </div>

          {/* Navigation */}
          <div className="flex flex-col gap-4">
            <h4 className="font-mono text-[12px] leading-[100%] tracking-tight uppercase text-base-400">
              Navigation
            </h4>
            <div className="flex flex-col gap-3">
              <a 
                href="#how-it-works" 
                className="font-sans text-[13px] leading-[100%] text-base-400 hover:text-accent-300 transition-colors duration-200"
              >
                How it Works
              </a>
              <a 
                href="#examples" 
                className="font-sans text-[13px] leading-[100%] text-base-400 hover:text-accent-300 transition-colors duration-200"
              >
                Use cases
              </a>
            </div>
          </div>

          {/* Legal */}
          <div className="flex flex-col gap-4">
            <h4 className="font-mono text-[12px] leading-[100%] tracking-tight uppercase text-base-400">
              Legal
            </h4>
            <div className="flex flex-col gap-3">
              <a 
                href="https://github.com/sev101/ganttdown/blob/main/LICENSE" 
                target="_blank"
                rel="noopener noreferrer"
                className="font-sans text-[13px] leading-[100%] text-base-400 hover:text-accent-300 transition-colors duration-200"
              >
                MIT License
              </a>
            </div>
          </div>
        </div>

        {/* Copyright */}
        <div className="mt-12 pt-8 border-t border-base-200">
          <p className="font-sans text-[12px] text-base-400">
            @Ganttdown {new Date().getFullYear()}. All rights reserved.
          </p>
        </div>
      </div>
    </footer>
  );
}
